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
	Port           string
	MongoURI       string
	MongoDB        string
	JWTSecret      string
	TokenTTL       time.Duration
	EventsAPIURL   string
	AnthropicKey   string // facultatif : sans clé, les recommandations utilisent l'algorithme local
	AnthropicModel string
}

// Load lit l'environnement. Le secret JWT est obligatoire : sans lui, le service refuse de démarrer.
func Load() (Config, error) {
	cfg := Config{
		Port:           getenv("PORT", "8082"),
		MongoURI:       getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:        getenv("MONGO_DB", "agora_members"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		EventsAPIURL:   getenv("EVENTS_API_URL", "http://localhost:8081"),
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicModel: getenv("ANTHROPIC_MODEL", "claude-opus-5-5"),
	}
	if _, err := strconv.ParseUint(cfg.Port, 10, 16); err != nil {
		return Config{}, fmt.Errorf("PORT invalide %q : %w", cfg.Port, err)
	}
	if len(cfg.JWTSecret) < MinSecretBytes {
		return Config{}, errors.New("JWT_SECRET doit contenir au moins 32 caractères (exemple : openssl rand -hex 32)")
	}
	ttl, err := time.ParseDuration(getenv("TOKEN_TTL", "24h"))
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("TOKEN_TTL invalide : %q", os.Getenv("TOKEN_TTL"))
	}
	cfg.TokenTTL = ttl
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
