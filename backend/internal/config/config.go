// Package config loads the backend configuration from environment
// variables (with a local .env file for development).
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every setting the backend needs.
type Config struct {
	Port        string
	Env         string
	DatabaseURL string
	JWTSecret   string
	JTTLifetime time.Duration
}

// Load reads .env (if present, in the backend dir or the repo root) and
// builds a Config. Missing required settings return an error listing them
// by name; values are never logged.
func Load() (*Config, error) {
	_ = godotenv.Load(".env")            // when run from backend/
	_ = godotenv.Load("../.env")         // when run from repo root
	_ = godotenv.Load()                  // already-loaded values win

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		Env:         getEnv("ENV", "development"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}

	ttlHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "72"))
	if err != nil || ttlHours <= 0 {
		return nil, fmt.Errorf("JWT_TTL_HOURS must be a positive integer")
	}
	cfg.JTTLifetime = time.Duration(ttlHours) * time.Hour

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required settings: %v (see .env.example)", missing)
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}