package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration values.
type Config struct {
	TMDBAPIToken string
	JWTSecret    string
	Port         string
	DBPath       string
}

// Load reads configuration from environment variables and .env file.
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()

	cfg := &Config{
		TMDBAPIToken: os.Getenv("TMDB_API_TOKEN"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		Port:         os.Getenv("PORT"),
		DBPath:       os.Getenv("DB_PATH"),
	}

	// Defaults
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "cinelog.db"
	}

	// Validate required fields
	if cfg.TMDBAPIToken == "" {
		return nil, fmt.Errorf("TMDB_API_TOKEN is required. See .env.example for setup instructions")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required. Generate one with: openssl rand -hex 32")
	}

	return cfg, nil
}
