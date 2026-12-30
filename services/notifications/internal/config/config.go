// Package config lit la configuration du service depuis les variables d'environnement.
package config

import (
	"errors"
	"fmt"
	"net/mail"
	"os"
)

// Config regroupe tous les réglages du service notifications.
type Config struct {
	NatsURL       string
	EventsAPIURL  string
	MembersAPIURL string
	ServiceAPIKey string
	SMTPAddr      string
	MailFrom      *mail.Address
	WebURL        string // adresse publique du site, pour le lien de l'e-mail
}

// Load lit l'environnement. Sans clé de service, aucune adresse ne peut être lue : le service refuse de
// démarrer plutôt que d'échouer à chaque annonce.
func Load() (Config, error) {
	cfg := Config{
		NatsURL:       getenv("NATS_URL", "nats://localhost:4222"),
		EventsAPIURL:  getenv("EVENTS_API_URL", "http://localhost:8081"),
		MembersAPIURL: getenv("MEMBERS_API_URL", "http://localhost:8082"),
		ServiceAPIKey: os.Getenv("SERVICE_API_KEY"),
		SMTPAddr:      getenv("SMTP_ADDR", "localhost:1025"),
		WebURL:        getenv("WEB_URL", "http://localhost:3000"),
	}
	if cfg.ServiceAPIKey == "" {
		return Config{}, errors.New("SERVICE_API_KEY est obligatoire : la même que celle de members")
	}
	from, err := mail.ParseAddress(getenv("MAIL_FROM", "Agora <bonjour@agora.test>"))
	if err != nil {
		return Config{}, fmt.Errorf("MAIL_FROM invalide : %w", err)
	}
	cfg.MailFrom = from
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
