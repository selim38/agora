// Commande seed : crée le compte de démonstration s'il n'existe pas encore (idempotente).
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"

	"github.com/agora-demo/agora/services/members/internal/auth"
	"github.com/agora-demo/agora/services/members/internal/config"
	"github.com/agora-demo/agora/services/members/internal/eventsclient"
	"github.com/agora-demo/agora/services/members/internal/member"
)

// Compte de démonstration documenté dans le README. Il n'existe que dans les bases locales.
const (
	demoEmail    = "demo@agora.test"
	demoPassword = "agora-demo-2026" //nolint:gosec // identifiant de démonstration public, documenté dans le README
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "members-seed")
	if err := run(logger); err != nil {
		logger.Error("échec du seed", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	repo := member.NewMongoRepository(client.Database(cfg.MongoDB))
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	svc := member.NewService(repo, eventsclient.New(cfg.EventsAPIURL),
		auth.NewTokens(cfg.JWTSecret, cfg.TokenTTL, time.Now), time.Now, bcrypt.DefaultCost)

	_, err = svc.SignUp(ctx, member.SignUpInput{
		Email: demoEmail, Password: demoPassword,
		FirstName: "Camille", LastName: "Démo", Company: "Atelier Nord",
		Interests: []string{"finance", "ia", "networking"},
	})
	switch {
	case errors.Is(err, member.ErrEmailTaken):
		logger.Info("le compte de démonstration existe déjà", "email", demoEmail)
		return nil
	case err != nil:
		return err
	}
	logger.Info("compte de démonstration créé", "email", demoEmail)
	return nil
}
