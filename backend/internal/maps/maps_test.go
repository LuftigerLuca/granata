package maps_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func seededPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func TestListReturnsThePoolInDisplayOrder(t *testing.T) {
	svc := maps.NewService(seededPool(t))

	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	var slugs []string
	for _, m := range got {
		slugs = append(slugs, m.Slug)
		if len(m.Layers) == 0 {
			t.Errorf("map %s has no layers", m.Slug)
		}
	}
	want := []string{"ancient", "anubis", "dust2", "inferno", "mirage", "nuke", "overpass", "train"}
	if len(slugs) != len(want) {
		t.Fatalf("slugs = %v, want %v", slugs, want)
	}
	for i := range want {
		if slugs[i] != want[i] {
			t.Fatalf("slugs = %v, want %v", slugs, want)
		}
	}
}

func TestLayersAreOrderedByPosition(t *testing.T) {
	svc := maps.NewService(seededPool(t))

	nuke, err := svc.Get(context.Background(), "nuke")
	if err != nil {
		t.Fatal(err)
	}
	if nuke.Name != "Nuke" || len(nuke.Layers) != 2 || nuke.Layers[0].Slug != "upper" || nuke.Layers[1].Slug != "lower" {
		t.Errorf("Nuke = %+v, want the layers upper and lower in that order", nuke)
	}
	if nuke.Layers[0].Radar != nil || nuke.Layers[0].AltitudeMin != nil || nuke.Layers[0].AltitudeMax != nil {
		t.Errorf("seeded layer %+v has radar or altitude data that was never seeded", nuke.Layers[0])
	}
}

func TestRadarAndAltitudeAreReturnedWhenKnown(t *testing.T) {
	pool := seededPool(t)
	exec(t, pool, `UPDATE map_layers SET altitude_min = -500, altitude_max = 10,
		radar_image_path = '/radar/nuke_lower.webp', radar_width = 1024, radar_height = 1024,
		radar_origin_x = -3453, radar_origin_y = 2887, radar_scale = 7
		WHERE slug = 'lower'`)
	svc := maps.NewService(pool)

	nuke, err := svc.Get(context.Background(), "nuke")
	if err != nil {
		t.Fatal(err)
	}
	lower := nuke.Layers[1]
	if lower.AltitudeMin == nil || *lower.AltitudeMin != -500 || lower.AltitudeMax == nil || *lower.AltitudeMax != 10 {
		t.Errorf("altitude = %v..%v, want -500..10", lower.AltitudeMin, lower.AltitudeMax)
	}
	want := maps.Radar{ImagePath: "/radar/nuke_lower.webp", Width: 1024, Height: 1024, OriginX: -3453, OriginY: 2887, Scale: 7}
	if lower.Radar == nil || *lower.Radar != want {
		t.Errorf("radar = %+v, want %+v", lower.Radar, want)
	}
}

func TestInactiveMapsAreHidden(t *testing.T) {
	pool := seededPool(t)
	exec(t, pool, `UPDATE maps SET active = false WHERE slug = 'train'`)
	svc := maps.NewService(pool)

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range list {
		if m.Slug == "train" {
			t.Error("the inactive map is listed")
		}
	}
	if _, err := svc.Get(context.Background(), "train"); !errors.Is(err, maps.ErrNotFound) {
		t.Errorf("Get(train) = %v, want ErrNotFound", err)
	}
}

func TestGetUnknownMap(t *testing.T) {
	svc := maps.NewService(seededPool(t))
	if _, err := svc.Get(context.Background(), "atlantis"); !errors.Is(err, maps.ErrNotFound) {
		t.Errorf("Get() = %v, want ErrNotFound", err)
	}
}

func TestAMapWithoutLayersHasAnEmptyList(t *testing.T) {
	pool := seededPool(t)
	exec(t, pool, `INSERT INTO maps (slug, name, sort_order) VALUES ('empty', 'Empty', 99)`)
	svc := maps.NewService(pool)

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	last := list[len(list)-1]
	if last.Slug != "empty" || last.Layers == nil || len(last.Layers) != 0 {
		t.Errorf("last map = %+v, want an empty, non-nil layer list", last)
	}
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	pool := seededPool(t)

	t.Run("list", func(t *testing.T) {
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			_, err := maps.NewService(db).List(context.Background())
			return err
		})
	})
	t.Run("get", func(t *testing.T) {
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			_, err := maps.NewService(db).Get(context.Background(), "nuke")
			return err
		})
	})
}
