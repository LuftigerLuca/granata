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
	if got := count(t, pool, `SELECT count(*) FROM map_layers`); got != 10 {
		t.Errorf("layers = %d, want 10", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers l JOIN maps m ON m.id = l.map_id WHERE m.slug = 'nuke'`); got != 2 {
		t.Errorf("layers of nuke = %d, want 2", got)
	}
}

func TestSeedGivesEveryLayerItsRadar(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM map_layers WHERE radar_image_path IS NULL`); got != 0 {
		t.Errorf("layers without radar = %d, want 0", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers WHERE radar_width <> 1024 OR radar_height <> 1024`); got != 0 {
		t.Errorf("layers with another image size than 1024 x 1024 = %d, want 0", got)
	}
}

func TestSeedHasTheValuesOfTheOverviewFiles(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)

	tests := []struct {
		slug, layer, image string
		originX, originY   float64
		scale              float64
		altMin, altMax     any
	}{
		{"ancient", "default", "/radar/ancient.png", -2953, 2164, 5, nil, nil},
		{"anubis", "default", "/radar/anubis.png", -2796, 3328, 5.22, nil, nil},
		{"dust2", "default", "/radar/dust2.png", -2476, 3239, 4.4, nil, nil},
		{"inferno", "default", "/radar/inferno.png", -2087, 3870, 4.9, nil, nil},
		{"mirage", "default", "/radar/mirage.png", -3230, 1713, 5, nil, nil},
		{"nuke", "default", "/radar/nuke.png", -3453, 2887, 7, -495.0, 10000.0},
		{"nuke", "lower", "/radar/nuke_lower.png", -3453, 2887, 7, -10000.0, -495.0},
		{"overpass", "default", "/radar/overpass.png", -4831, 1781, 5.2, nil, nil},
		{"train", "default", "/radar/train.png", -2308, 2078, 4.082077, -50.0, 20000.0},
		{"train", "lower", "/radar/train_lower.png", -2308, 2078, 4.082077, -5000.0, -50.0},
	}
	for _, tt := range tests {
		t.Run(tt.slug+"/"+tt.layer, func(t *testing.T) {
			var image string
			var x, y, scale float64
			var altMin, altMax *float64
			err := pool.QueryRow(context.Background(), `
				SELECT l.radar_image_path, l.radar_origin_x, l.radar_origin_y, l.radar_scale, l.altitude_min, l.altitude_max
				FROM map_layers l JOIN maps m ON m.id = l.map_id
				WHERE m.slug = $1 AND l.slug = $2`, tt.slug, tt.layer).
				Scan(&image, &x, &y, &scale, &altMin, &altMax)
			if err != nil {
				t.Fatal(err)
			}
			if image != tt.image || x != tt.originX || y != tt.originY || scale != tt.scale {
				t.Errorf("radar = %s %v %v %v, want %s %v %v %v", image, x, y, scale, tt.image, tt.originX, tt.originY, tt.scale)
			}
			for name, pair := range map[string]struct {
				got  *float64
				want any
			}{"altitude_min": {altMin, tt.altMin}, "altitude_max": {altMax, tt.altMax}} {
				switch {
				case pair.want == nil && pair.got != nil:
					t.Errorf("%s = %v, want NULL", name, *pair.got)
				case pair.want != nil && (pair.got == nil || *pair.got != pair.want.(float64)):
					t.Errorf("%s = %v, want %v", name, pair.got, pair.want)
				}
			}
		})
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)
	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps`); got != 8 {
		t.Errorf("maps after seeding twice = %d, want 8", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers`); got != 10 {
		t.Errorf("layers after seeding twice = %d, want 10", got)
	}
}

func TestSeedRestoresEditedValues(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)
	mustExec(t, pool, `UPDATE maps SET name = 'Renamed', sort_order = 99 WHERE slug = 'mirage'`)
	mustExec(t, pool, `UPDATE map_layers SET radar_scale = 99, altitude_min = NULL WHERE slug = 'lower'`)

	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps WHERE slug = 'mirage' AND name = 'Mirage' AND sort_order = 5 AND active`); got != 1 {
		t.Error("the seed did not restore name and order of mirage")
	}
	if got := count(t, pool, `SELECT count(*) FROM map_layers WHERE slug = 'lower' AND radar_scale <> 99 AND altitude_min IS NOT NULL`); got != 2 {
		t.Errorf("restored lower layers = %d, want 2 (nuke and train)", got)
	}
}

func TestSeedKeepsWhatAdminsDecided(t *testing.T) {
	pool := migratedPool(t)
	seed(t, pool)
	mustExec(t, pool, `UPDATE maps SET active = false WHERE slug = 'mirage'`)

	seed(t, pool)

	if got := count(t, pool, `SELECT count(*) FROM maps WHERE slug = 'mirage' AND active`); got != 0 {
		t.Error("the seed activated mirage again")
	}
}

func TestSeedFailsWithoutTheSchema(t *testing.T) {
	pool := newPool(t)
	if err := db.Seed(context.Background(), pool); err == nil {
		t.Error("Seed() without migrations = nil, want error")
	}
}
