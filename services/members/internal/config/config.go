// Package config lit la configuration du service depuis les variables d'environnement.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// MinSecretBytes est la longueur minimale du secret JWT (256 bits pour HS256).
const MinSecretBytes = 32

// Config regroupe tous les réglages du service members.
type Config struct {
	Port            string
	MongoURI        string
	MongoDB         string
	JWTSecret       string
	TokenTTL        time.Duration // jeton d'accès (JWT)
	RefreshTokenTTL time.Duration // jeton de rafraîchissement
	EventsAPIURL    string
	NatsURL         string // facultatif : sans NATS, les places attribuées restent dans la boîte d'envoi
	ServiceAPIKey   string // facultatif : sans clé, les routes /internal refusent tous les appels
	AnthropicKey    string // facultatif : sans clé, les recommandations utilisent l'algorithme local
	AnthropicModel  string
}

// Load lit l'environnement. Le secret JWT est obligatoire : sans lui, le service refuse de démarrer.
func Load() (Config, error) {
	cfg := Config{
		Port:           getenv("PORT", "8082"),
		MongoURI:       getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:        getenv("MONGO_DB", "agora_members"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		EventsAPIURL:   getenv("EVENTS_API_URL", "http://localhost:8081"),
		NatsURL:        os.Getenv("NATS_URL"),
		ServiceAPIKey:  os.Getenv("SERVICE_API_KEY"),
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicModel: getenv("ANTHROPIC_MODEL", "claude-opus-5-5"),
	}
	_, err := strconv.ParseUint(cfg.Port, 10, 16)
	if err != nil {
		return Config{}, fmt.Errorf("PORT invalide %q : %w", cfg.Port, err)
	}
	if len(cfg.JWTSecret) < MinSecretBytes {
		return Config{}, errors.New("JWT_SECRET doit contenir au moins 32 caractères (exemple : openssl rand -hex 32)")
	}
	if cfg.TokenTTL, err = duration("TOKEN_TTL", "15m"); err != nil {
		return Config{}, err
	}
	if cfg.RefreshTokenTTL, err = duration("REFRESH_TOKEN_TTL", "720h"); err != nil { // 30 jours
		return Config{}, err
	}
	return cfg, nil
}

// duration lit une durée strictement positive (« 15m », « 24h »).
func duration(key, fallback string) (time.Duration, error) {
	d, err := time.ParseDuration(getenv(key, fallback))
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s invalide : %q", key, os.Getenv(key))
	}
	return d, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
