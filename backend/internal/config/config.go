// Package config reads the runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"strconv"
)

const defaultAddr = ":8080"

// Config holds the runtime configuration of the backend.
type Config struct {
	// Addr is the TCP address the HTTP server listens on.
	Addr string
	// DatabaseURL is the Postgres connection string.
	DatabaseURL string
	// CookieSecure marks the session cookie as Secure. It is on by default and
	// only turned off for local development over plain HTTP.
	CookieSecure bool
}

// Load builds a Config from the given environment lookup function.
// DATABASE_URL is required, ADDR defaults to ":8080" and COOKIE_SECURE to true.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:         getenv("ADDR"),
		DatabaseURL:  getenv("DATABASE_URL"),
		CookieSecure: true,
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	if v := getenv("COOKIE_SECURE"); v != "" {
		secure, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("COOKIE_SECURE must be true or false: %w", err)
		}
		cfg.CookieSecure = secure
	}
	return cfg, nil
}
