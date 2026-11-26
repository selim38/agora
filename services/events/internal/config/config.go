// Package config lit la configuration du service depuis les variables d'environnement.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config regroupe tous les réglages du service events.
type Config struct {
	Port        string // port HTTP d'écoute
	MongoURI    string // chaîne de connexion MongoDB
	MongoDB     string // nom de la base
	AdminAPIKey string // clé exigée pour créer, modifier ou supprimer un événement
}

// Load lit l'environnement et applique des valeurs par défaut adaptées au développement local.
func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8081"),
		MongoURI:    getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:     getenv("MONGO_DB", "agora_events"),
		AdminAPIKey: os.Getenv("ADMIN_API_KEY"),
	}
	if _, err := strconv.ParseUint(cfg.Port, 10, 16); err != nil {
		return Config{}, fmt.Errorf("PORT invalide %q : %w", cfg.Port, err)
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
