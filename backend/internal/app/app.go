// Package app wires configuration, database and HTTP server together.
package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/config"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/imaging"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/news"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/storage"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
	"github.com/LuftigerLuca/granata/backend/internal/usage"
)

// Execute runs the command given on the command line: no argument starts the
// server, "invite" prints a new invitation code, "admin <name>" makes an account an admin and
// "migrate-media" copies the screenshots from the media directory to the bucket.
func Execute(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer, log *slog.Logger) error {
	switch {
	case len(args) == 0:
		return Run(ctx, getenv, log)
	case len(args) == 1 && args[0] == "invite":
		return Invite(ctx, getenv, stdout, log)
	case len(args) == 2 && args[0] == "admin":
		return MakeAdmin(ctx, args[1], getenv, stdout)
	case len(args) == 1 && args[0] == "migrate-media":
		return MigrateMedia(ctx, getenv, stdout)
	default:
		return fmt.Errorf("unknown command %q (usage: server [invite | admin <name> | migrate-media])", strings.Join(args, " "))
	}
}

// Run starts the backend and blocks until ctx is cancelled or a fatal error occurs.
func Run(ctx context.Context, getenv func(string) string, log *slog.Logger) error {
	cfg, pool, err := open(ctx, getenv)
	if err != nil {
		return err
	}
	defer pool.Close()

	screenshots := storage.NewBucket(cfg.S3)
	demoFiles, err := storage.Open(filepath.Join(cfg.MediaDir, "demos"))
	if err != nil {
		return err
	}
	defer func() { _ = demoFiles.Close() }()

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}

	// The worker ends before the files and the database are closed.
	demoSvc := demos.NewService(pool, demoFiles, demofile.Parse)
	workerCtx, stopWorker := context.WithCancel(ctx)
	var worker sync.WaitGroup
	worker.Go(func() { demoSvc.Run(workerCtx) })
	defer worker.Wait()
	defer stopWorker()

	// The streams of live sessions would otherwise hold up the shutdown.
	hub := live.NewHub()
	defer context.AfterFunc(ctx, hub.Close)()

	log.Info("listening", "addr", ln.Addr().String())
	handler := server.New(pool, auth.NewService(pool), maps.NewService(pool), lineups.NewService(pool, screenshots, imaging.Normalize), demoSvc, strats.NewService(pool), usage.NewService(pool, screenshots, demoFiles), news.NewService(pool), hub, server.Options{CookieSecure: cfg.CookieSecure, TrustedProxies: cfg.TrustedProxies})
	return server.Serve(ctx, ln, handler)
}

// Invite creates an invitation without an inviting user and prints its code.
// It is how the first account of a fresh installation is created.
func Invite(ctx context.Context, getenv func(string) string, stdout io.Writer, log *slog.Logger) error {
	_, pool, err := open(ctx, getenv)
	if err != nil {
		return err
	}
	defer pool.Close()

	invitation, err := auth.NewService(pool).CreateInvitation(ctx, uuid.NullUUID{})
	if err != nil {
		return err
	}
	log.Info("invitation created", "expires_at", invitation.ExpiresAt)
	_, err = fmt.Fprintln(stdout, invitation.Code)
	return err
}

// MakeAdmin gives an account the admin role. It is how a fresh installation gets its first admin.
func MakeAdmin(ctx context.Context, username string, getenv func(string) string, stdout io.Writer) error {
	_, pool, err := open(ctx, getenv)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := auth.NewService(pool).MakeAdmin(ctx, username); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%s is an admin now.\n", username)
	return err
}

// MigrateMedia copies the screenshots that are still in the media directory to the bucket and
// prints what happened to them. It changes nothing in the directory and can run again.
func MigrateMedia(ctx context.Context, getenv func(string) string, stdout io.Writer) error {
	cfg, pool, err := open(ctx, getenv)
	if err != nil {
		return err
	}
	defer pool.Close()
	old, err := storage.Open(cfg.MediaDir)
	if err != nil {
		return err
	}
	defer func() { _ = old.Close() }()

	moved, err := lineups.MigrateMedia(ctx, pool, old, storage.NewBucket(cfg.S3))
	for _, name := range moved.Missing {
		_, _ = fmt.Fprintf(stdout, "missing: %s\n", name)
	}
	_, _ = fmt.Fprintf(stdout, "%d copied, %d skipped, %d missing\n", moved.Copied, moved.Skipped, len(moved.Missing))
	if err == nil && len(moved.Missing) > 0 {
		err = fmt.Errorf("%d screenshots are neither in the bucket nor in %s", len(moved.Missing), cfg.MediaDir)
	}
	return err
}

// open reads the configuration and connects to a migrated and seeded database.
func open(ctx context.Context, getenv func(string) string) (config.Config, *pgxpool.Pool, error) {
	cfg, err := config.Load(getenv)
	if err != nil {
		return config.Config{}, nil, err
	}
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return config.Config{}, nil, err
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		return config.Config{}, nil, err
	}
	if err := db.Seed(ctx, pool); err != nil {
		pool.Close()
		return config.Config{}, nil, err
	}
	return cfg, pool, nil
}
