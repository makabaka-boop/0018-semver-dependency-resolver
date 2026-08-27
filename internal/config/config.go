package config

import (
	"os"
)

// Config holds all runtime configuration for the service.
type Config struct {
	Port       string
	DBPath     string
	ListenAddr string
}

// Load reads configuration from environment variables with sane defaults.
func Load() Config {
	cfg := Config{
		Port:       getEnv("PORT", "8080"),
		DBPath:     getEnv("DB_PATH", "data/resolver.db"),
		ListenAddr: getEnv("LISTEN_ADDR", ":8080"),
	}
	if cfg.Port != "" && cfg.ListenAddr == ":8080" {
		cfg.ListenAddr = ":" + cfg.Port
	}
	return cfg
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
