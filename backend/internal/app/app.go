// Package app wires configuration, database and HTTP server together.
package app

import (
	"context"
	"log/slog"
	"net"

	"github.com/LuftigerLuca/granata/backend/internal/config"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

// Run starts the backend and blocks until ctx is cancelled or a fatal error occurs.
func Run(ctx context.Context, getenv func(string) string, log *slog.Logger) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}

	log.Info("listening", "addr", ln.Addr().String())
	return server.Serve(ctx, ln, server.New(pool))
}
