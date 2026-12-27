// Package config reads the runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

const defaultAddr = ":8080"

// S3 is the bucket for the screenshots and how to reach it.
type S3 struct {
	// Endpoint is the address of the S3 service, such as http://s3:7070.
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

// Config holds the runtime configuration of the backend.
type Config struct {
	// Addr is the TCP address the HTTP server listens on.
	Addr string
	// DatabaseURL is the Postgres connection string.
	DatabaseURL string
	// MediaDir is the directory for the uploaded demos. Before the screenshots moved to S3, it
	// had them as well.
	MediaDir string
	// S3 is where the screenshots are.
	S3 S3
	// CookieSecure marks the session cookie as Secure. It is on by default and
	// only turned off for local development over plain HTTP.
	CookieSecure bool
	// TrustedProxies is the number of reverse proxies in front of the frontend that
	// append the address of their client to X-Forwarded-For.
	TrustedProxies int
}

// Load builds a Config from the given environment lookup function.
// DATABASE_URL, MEDIA_DIR and all S3 values are required, ADDR defaults to ":8080", COOKIE_SECURE to true
// and TRUSTED_PROXIES to 0, which ignores X-Forwarded-For.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:         getenv("ADDR"),
		DatabaseURL:  getenv("DATABASE_URL"),
		MediaDir:     getenv("MEDIA_DIR"),
		CookieSecure: true,
		S3: S3{
			Endpoint:  getenv("S3_ENDPOINT"),
			Region:    getenv("S3_REGION"),
			Bucket:    getenv("S3_BUCKET"),
			AccessKey: getenv("S3_ACCESS_KEY"),
			SecretKey: getenv("S3_SECRET_KEY"),
		},
	}
	for _, required := range []struct{ name, value string }{
		{"DATABASE_URL", cfg.DatabaseURL},
		{"MEDIA_DIR", cfg.MediaDir},
		{"S3_ENDPOINT", cfg.S3.Endpoint},
		{"S3_REGION", cfg.S3.Region},
		{"S3_BUCKET", cfg.S3.Bucket},
		{"S3_ACCESS_KEY", cfg.S3.AccessKey},
		{"S3_SECRET_KEY", cfg.S3.SecretKey},
	} {
		if required.value == "" {
			return Config{}, errors.New(required.name + " is required")
		}
	}
	if u, err := url.Parse(cfg.S3.Endpoint); err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return Config{}, fmt.Errorf("S3_ENDPOINT must be an http or https address: %q", cfg.S3.Endpoint)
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
