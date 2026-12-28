package config

import (
	"strings"
	"testing"
	"time"
)

const validSecret = "0123456789abcdef0123456789abcdef"

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, k := range []string{"PORT", "MONGO_URI", "MONGO_DB", "JWT_SECRET", "TOKEN_TTL", "REFRESH_TOKEN_TTL", "EVENTS_API_URL", "NATS_URL", "ANTHROPIC_API_KEY", "ANTHROPIC_MODEL"} {
		t.Setenv(k, env[k])
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, map[string]string{"JWT_SECRET": validSecret})
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8082" || cfg.MongoDB != "agora_members" || cfg.TokenTTL != 15*time.Minute || cfg.RefreshTokenTTL != 30*24*time.Hour ||
		cfg.EventsAPIURL != "http://localhost:8081" || cfg.AnthropicKey != "" {
		t.Errorf("valeurs par défaut inattendues : %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "secret absent", env: map[string]string{}, want: "JWT_SECRET"},
		{name: "secret trop court", env: map[string]string{"JWT_SECRET": "court"}, want: "JWT_SECRET"},
		{name: "port invalide", env: map[string]string{"JWT_SECRET": validSecret, "PORT": "abc"}, want: "PORT"},
		{name: "durée invalide", env: map[string]string{"JWT_SECRET": validSecret, "TOKEN_TTL": "demain"}, want: "TOKEN_TTL"},
		{name: "durée négative", env: map[string]string{"JWT_SECRET": validSecret, "TOKEN_TTL": "-1h"}, want: "TOKEN_TTL"},
		{name: "durée de rafraîchissement invalide", env: map[string]string{"JWT_SECRET": validSecret, "REFRESH_TOKEN_TTL": "0s"}, want: "REFRESH_TOKEN_TTL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("erreur = %v, attendu une erreur mentionnant %s", err, tt.want)
			}
		})
	}
}
