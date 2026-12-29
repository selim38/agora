// Commande members : démarre l'API des membres (comptes, connexion, inscriptions, recommandations).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/crypto/bcrypt"

	"github.com/selim38/agora/services/members/internal/auth"
	"github.com/selim38/agora/services/members/internal/broker"
	"github.com/selim38/agora/services/members/internal/config"
	"github.com/selim38/agora/services/members/internal/eventsclient"
	"github.com/selim38/agora/services/members/internal/httpx"
	"github.com/selim38/agora/services/members/internal/member"
	"github.com/selim38/agora/services/members/internal/metrics"
	"github.com/selim38/agora/services/members/internal/recommend"
	"github.com/selim38/agora/services/members/internal/telemetry"
)

func main() {
	// « events healthcheck » : utilisé par Docker, car l'image distroless ne contient ni curl ni shell.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "members")
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("arrêt sur erreur", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := telemetry.Setup(ctx, "members")
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = shutdownTracing(ctx) // envoie les derniers spans avant de quitter
	}()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI).SetMonitor(telemetry.MongoMonitor()))
	if err != nil {
		return fmt.Errorf("connexion MongoDB : %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			logger.Error("déconnexion MongoDB", "err", err)
		}
	}()
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		return fmt.Errorf("MongoDB injoignable : %w", err)
	}

	repo := member.NewMongoRepository(client.Database(cfg.MongoDB))
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}

	// 5 échecs de connexion en 15 minutes bloquent le compte visé jusqu'à la fin de la fenêtre.
	// Les échecs sont dans MongoDB : la limite est commune à toutes les instances.
	limiter := member.NewMongoLoginLimiter(client.Database(cfg.MongoDB), 5, 15*time.Minute, time.Now)
	if err := limiter.EnsureIndexes(ctx); err != nil {
		return err
	}

	registry := metrics.NewRegistry()
	business := metrics.NewBusiness(registry)

	tokens := auth.NewTokens(cfg.JWTSecret, cfg.TokenTTL, cfg.RefreshTokenTTL, time.Now)
	svc := member.NewService(repo, eventsclient.New(cfg.EventsAPIURL), tokens, time.Now, bcrypt.DefaultCost).
		WithRecommender(newRecommender(cfg, business, logger)).
		WithLoginLimiter(limiter).
		WithMetrics(business)

	stopRelay, err := startPromotionRelay(ctx, cfg, repo, logger)
	if err != nil {
		return err
	}
	defer stopRelay()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := client.Ping(r.Context(), nil); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "base de données injoignable", nil)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	// Métriques Prometheus : routes HTTP et faits métier (voir docs/adr/010).
	httpMetrics := metrics.NewHTTP(registry)
	mux.Handle("GET /metrics", metrics.Handler(registry))
	if cfg.ServiceAPIKey == "" {
		logger.Warn("SERVICE_API_KEY absente : les routes /internal refusent tous les appels")
	}
	member.NewHandler(svc, tokens, auth.MemberID, cfg.ServiceAPIKey).Register(mux)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           telemetry.Middleware(httpx.Chain(mux, httpMetrics.Middleware, httpx.Recover(logger), httpx.Logger(logger)), "members"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second, // les recommandations par LLM peuvent prendre quelques secondes
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("service démarré", "port", cfg.Port, "events_api", cfg.EventsAPIURL)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	logger.Info("arrêt demandé, fin des requêtes en cours")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("arrêt du serveur : %w", err)
	}
	logger.Info("service arrêté")
	return nil
}

// startPromotionRelay publie en arrière-plan les places attribuées depuis la liste d'attente. La fonction
// renvoyée attend la fin du passage en cours, avant que la connexion MongoDB ne se ferme.
func startPromotionRelay(ctx context.Context, cfg config.Config, repo *member.MongoRepository, logger *slog.Logger) (stop func(), err error) {
	if cfg.NatsURL == "" {
		logger.Info("NATS_URL absente : les places attribuées ne sont pas annoncées")
		return func() {}, nil
	}
	publisher, err := broker.Connect(cfg.NatsURL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		member.NewPromotionRelay(repo, publisher).Run(ctx, 2*time.Second)
	}()
	return func() {
		cancel()
		<-done
		publisher.Close()
	}, nil
}

func newRecommender(cfg config.Config, business *metrics.Business, logger *slog.Logger) member.Recommender {
	if cfg.AnthropicKey == "" {
		logger.Info("ANTHROPIC_API_KEY absente : recommandations par l'algorithme local")
		return recommend.Local{}
	}
	logger.Info("recommandations par l'API Claude", "model", cfg.AnthropicModel)
	// Transport instrumenté : l'appel à l'API Claude apparaît dans la trace, avec sa durée.
	return recommend.NewClaude(cfg.AnthropicKey, cfg.AnthropicModel, recommend.Local{}, business, logger,
		option.WithHTTPClient(&http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}))
}

// healthcheck interroge /healthz sur le port local et renvoie le code de sortie attendu par Docker.
func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Hôte fixe (127.0.0.1) et port numérique validé : aucune requête vers une adresse choisie de l'extérieur.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/healthz", nil) //nolint:gosec // voir ci-dessus
	if err != nil {
		return 1
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // voir ci-dessus
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
