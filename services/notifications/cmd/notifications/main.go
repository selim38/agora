// Commande notifications : prévient par e-mail les membres promus depuis la liste d'attente.
//
// Le service n'expose aucun port : il lit une file, appelle deux services et remet des e-mails.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/selim38/agora/services/notifications/internal/apiclient"
	"github.com/selim38/agora/services/notifications/internal/broker"
	"github.com/selim38/agora/services/notifications/internal/config"
	"github.com/selim38/agora/services/notifications/internal/mailer"
	"github.com/selim38/agora/services/notifications/internal/notification"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "notifications"))
	if err := run(); err != nil {
		slog.Error("arrêt sur erreur", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	queue, err := broker.Connect(cfg.NatsURL, 10*time.Second)
	if err != nil {
		return err
	}
	defer queue.Close()

	platform := apiclient.New(cfg.EventsAPIURL, cfg.MembersAPIURL, cfg.ServiceAPIKey)
	notifier := notification.NewNotifier(platform, mailer.New(cfg.SMTPAddr, cfg.MailFrom, time.Now), queue, cfg.WebURL, time.Now)

	slog.Info("service démarré", "smtp", cfg.SMTPAddr)
	queue.Run(ctx, notifier.Notify)
	slog.Info("service arrêté")
	return nil
}
