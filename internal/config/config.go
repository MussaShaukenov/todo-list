// Package config loads and validates runtime configuration from the environment.
// All variables carry the TODO_ prefix. Config is validated at boot so the
// service refuses to start with a missing or malformed setting rather than
// failing later under load.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds the service's runtime settings.
type Config struct {
	// HTTPAddr is the listen address for the HTTP server, e.g. ":8080".
	HTTPAddr string
	// DatabaseURL is the Postgres connection string (pgx pool DSN).
	DatabaseURL string
	// ShutdownTimeout bounds graceful shutdown before connections are forced closed.
	ShutdownTimeout time.Duration
}

// Load reads configuration from the environment and validates it. It returns an
// error listing the first invalid setting so a misconfigured service fails fast
// at boot.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        getenv("TODO_HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("TODO_DATABASE_URL"),
		ShutdownTimeout: 10 * time.Second,
	}

	if raw := os.Getenv("TODO_SHUTDOWN_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("TODO_SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = d
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("TODO_DATABASE_URL is required")
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("TODO_HTTP_ADDR must not be empty")
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("TODO_SHUTDOWN_TIMEOUT must be positive")
	}
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
