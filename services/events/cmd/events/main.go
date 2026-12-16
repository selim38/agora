// Commande events : démarre l'API REST des événements.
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

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/selim38/agora/services/events/internal/config"
	"github.com/selim38/agora/services/events/internal/event"
	"github.com/selim38/agora/services/events/internal/httpx"
	"github.com/selim38/agora/services/events/internal/metrics"
	"github.com/selim38/agora/services/events/internal/telemetry"
)

func main() {
	// « events healthcheck » : utilisé par Docker, car l'image distroless ne contient ni curl ni shell.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "events")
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
	if cfg.AdminAPIKey == "" {
		logger.Warn("ADMIN_API_KEY vide : la création, la modification et la suppression d'événements sont désactivées")
	}

	// Le contexte est annulé à la réception de Ctrl+C (SIGINT) ou de SIGTERM (envoyé par Docker).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := telemetry.Setup(ctx, "events")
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

	repo := event.NewMongoRepository(client.Database(cfg.MongoDB))
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	svc := event.NewService(repo, time.Now)

	mux := http.NewServeMux()
	// Liveness : le processus répond. Readiness : il peut aussi joindre sa base.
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
	// Métriques Prometheus : débit, erreurs et durée par route (voir docs/adr/010).
	registry := metrics.NewRegistry()
	httpMetrics := metrics.NewHTTP(registry)
	mux.Handle("GET /metrics", metrics.Handler(registry))
	event.NewHandler(svc, cfg.AdminAPIKey).Register(mux)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           telemetry.Middleware(httpx.Chain(mux, httpMetrics.Middleware, httpx.Recover(logger), httpx.Logger(logger)), "events"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("service démarré", "port", cfg.Port)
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

	// Arrêt propre : on n'accepte plus de connexions et on laisse 10 s aux requêtes en cours.
	logger.Info("arrêt demandé, fin des requêtes en cours")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("arrêt du serveur : %w", err)
	}
	logger.Info("service arrêté")
	return nil
}

// healthcheck interroge /healthz sur le port local et renvoie le code de sortie attendu par Docker.
func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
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
