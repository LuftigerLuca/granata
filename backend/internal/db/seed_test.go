package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
)

func count(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func seed(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := db.Seed(context.Background(), pool); err != nil {
		t.Fatalf("Seed() = %v, want nil", err)
	}
}

func TestSeedFillsTheMapPool(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps WHERE active`); got != 8 {
		t.Errorf("active maps = %d, want 8", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers`); got != 9 {
		t.Errorf("layers = %d, want 9", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers l JOIN maps m ON m.id = l.map_id WHERE m.slug = 'nuke'`); got != 2 {
		t.Errorf("layers of nuke = %d, want 2", got)
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)
	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps`); got != 8 {
		t.Errorf("maps after seeding twice = %d, want 8", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers`); got != 9 {
		t.Errorf("layers after seeding twice = %d, want 9", got)
	}
}

func TestSeedRestoresNamesAndKeepsLaterData(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)
	mustExec(t, pool, `UPDATE maps SET name = 'Renamed', sort_order = 99, active = false WHERE slug = 'mirage'`)
	mustExec(t, pool, `UPDATE map_layers SET radar_image_path = '/radar/mirage.webp', radar_width = 1024, radar_height = 1024,
		radar_origin_x = -3230, radar_origin_y = 1713, radar_scale = 5 WHERE slug = 'default'`)

	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps WHERE slug = 'mirage' AND name = 'Mirage' AND sort_order = 5 AND active`); got != 1 {
		t.Error("the seed did not restore name, order and active flag of mirage")
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers WHERE radar_image_path IS NOT NULL`); got != 7 {
		t.Errorf("layers with radar data after seeding = %d, want the 7 that had it", got)
	}
}

func TestSeedFailsWithoutTheSchema(t *testing.T) {
	pool := newPool(t)
	if err := db.Seed(context.Background(), pool); err == nil {
		t.Error("Seed() without migrations = nil, want error")
	}
}
