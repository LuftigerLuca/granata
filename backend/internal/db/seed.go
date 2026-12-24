package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db/seed"
)

// Seed applies the reference data (the map pool). It is idempotent and meant to
// run on every start, after the migrations.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, seed.Maps); err != nil {
		return fmt.Errorf("seed maps: %w", err)
	}
	return nil
}
