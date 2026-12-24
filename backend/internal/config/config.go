// Package config reads the runtime configuration from the environment.
package config

import "errors"

const defaultAddr = ":8080"

// Config holds the runtime configuration of the backend.
type Config struct {
	// Addr is the TCP address the HTTP server listens on.
	Addr string
	// DatabaseURL is the Postgres connection string.
	DatabaseURL string
}

// Load builds a Config from the given environment lookup function.
// DATABASE_URL is required, ADDR defaults to ":8080".
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:        getenv("ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	return cfg, nil
}
