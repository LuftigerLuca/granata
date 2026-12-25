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
	// MediaDir is the directory for the uploaded images.
	MediaDir string
	// CookieSecure marks the session cookie as Secure. It is on by default and
	// only turned off for local development over plain HTTP.
	CookieSecure bool
	// TrustedProxies is the number of reverse proxies in front of the frontend that
	// append the address of their client to X-Forwarded-For.
	TrustedProxies int
}

// Load builds a Config from the given environment lookup function.
// DATABASE_URL and MEDIA_DIR are required, ADDR defaults to ":8080" COOKIE_SECURE to true
// and TRUSTED_PROXIES to 0, which ignores X-Forwarded-For.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:         getenv("ADDR"),
		DatabaseURL:  getenv("DATABASE_URL"),
		MediaDir:     getenv("MEDIA_DIR"),
		CookieSecure: true,
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.MediaDir == "" {
		return Config{}, errors.New("MEDIA_DIR is required")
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
	if v := getenv("TRUSTED_PROXIES"); v != "" {
		proxies, err := strconv.Atoi(v)
		if err != nil || proxies < 0 {
			return Config{}, fmt.Errorf("TRUSTED_PROXIES must be a number from 0: %q", v)
		}
		cfg.TrustedProxies = proxies
	}
	return cfg, nil
}
