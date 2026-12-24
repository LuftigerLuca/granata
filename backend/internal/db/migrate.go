package db

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/LuftigerLuca/granata/backend/internal/db/migrations"
)

// Migrate applies all pending migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return migrate(ctx, pool, migrations.FS)
}

// Rollback reverts all applied migrations. It is meant for tests and for
// resetting a local database.
func Rollback(ctx context.Context, pool *pgxpool.Pool) error {
	return rollback(ctx, pool, migrations.FS)
}

func migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	return withProvider(pool, fsys, func(p *goose.Provider) error {
		if _, err := p.Up(ctx); err != nil {
			return fmt.Errorf("apply migrations: %w", err)
		}
		return nil
	})
}

func rollback(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	return withProvider(pool, fsys, func(p *goose.Provider) error {
		if _, err := p.DownTo(ctx, 0); err != nil {
			return fmt.Errorf("revert migrations: %w", err)
		}
		return nil
	})
}

// withProvider gives fn a goose provider that runs on a database/sql handle of the pool.
func withProvider(pool *pgxpool.Pool, fsys fs.FS, fn func(*goose.Provider) error) error {
	conn := stdlib.OpenDBFromPool(pool)
	defer func() { _ = conn.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, conn, fsys)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	return fn(provider)
}
