package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("MONGO_URI", "")
	t.Setenv("MONGO_DB", "")
	t.Setenv("ADMIN_API_KEY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() erreur inattendue : %v", err)
	}
	if cfg.Port != "8081" || cfg.MongoURI != "mongodb://localhost:27017" || cfg.MongoDB != "agora_events" {
		t.Errorf("valeurs par défaut inattendues : %+v", cfg)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("MONGO_URI", "mongodb://mongo:27017")
	t.Setenv("MONGO_DB", "test")
	t.Setenv("ADMIN_API_KEY", "secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() erreur inattendue : %v", err)
	}
	want := Config{Port: "9000", MongoURI: "mongodb://mongo:27017", MongoDB: "test", AdminAPIKey: "secret"}
	if cfg != want {
		t.Errorf("Load() = %+v, attendu %+v", cfg, want)
	}
}

func TestLoadInvalidPort(t *testing.T) {
	t.Setenv("PORT", "pas-un-port")
	if _, err := Load(); err == nil {
		t.Fatal("Load() devait refuser un port invalide")
	}
}
