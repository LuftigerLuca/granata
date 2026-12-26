package db

import (
	"context"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"

	"github.com/LuftigerLuca/granata/backend/internal/db/migrations"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func mapFS(files map[string]string) fs.FS {
	m := fstest.MapFS{}
	for name, content := range files {
		m[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return m
}

func TestMigrateFailures(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		files       map[string]string
		wantUpErr   bool
		wantDownErr bool
	}{
		{
			name:        "no migrations",
			files:       nil,
			wantUpErr:   true,
			wantDownErr: true,
		},
		{
			name:      "failing up migration",
			files:     map[string]string{"00001_bad.sql": "-- +goose Up\nSELECT * FROM does_not_exist;\n"},
			wantUpErr: true,
			// nothing was applied, so there is nothing to revert
		},
		{
			name:        "failing down migration",
			files:       map[string]string{"00001_bad_down.sql": "-- +goose Up\nSELECT 1;\n-- +goose Down\nDROP TABLE does_not_exist;\n"},
			wantDownErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool, err := Connect(ctx, testutil.StartPostgres(t))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(pool.Close)
			fsys := mapFS(tt.files)

			err = migrate(ctx, pool, fsys)
			if tt.wantUpErr && err == nil {
				t.Fatal("migrate() = nil, want error")
			}
			if !tt.wantUpErr && err != nil {
				t.Fatalf("migrate() = %v, want nil", err)
			}

			err = rollback(ctx, pool, fsys)
			if tt.wantDownErr && err == nil {
				t.Error("rollback() = nil, want error")
			}
			if !tt.wantDownErr && err != nil {
				t.Errorf("rollback() = %v, want nil", err)
			}
		})
	}
}

// migrationsUpTo returns the embedded migrations with a version up to max.
func migrationsUpTo(t *testing.T, max int) fs.FS {
	t.Helper()
	files := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		var version int
		if _, err := fmt.Sscanf(e.Name(), "%d_", &version); err != nil || version > max {
			continue
		}
		data, err := fs.ReadFile(migrations.FS, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = &fstest.MapFile{Data: data}
	}
	return files
}

func layerSlugs(t *testing.T, pool interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT slug FROM map_layers ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var slugs []string
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			t.Fatal(err)
		}
		slugs = append(slugs, slug)
	}
	return slugs
}

// TestRenamingTheUpperLayerOfNuke checks the data migration on a database that
// was seeded before it existed.
func TestRenamingTheUpperLayerOfNuke(t *testing.T) {
	ctx := context.Background()
	pool, err := Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if err := migrate(ctx, pool, migrationsUpTo(t, 2)); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`INSERT INTO maps (id, slug, name) VALUES ('00000000-0000-0000-0000-0000000000a1', 'nuke', 'Nuke')`,
		`INSERT INTO map_layers (map_id, slug, name, position) VALUES
			('00000000-0000-0000-0000-0000000000a1', 'upper', 'Upper', 1),
			('00000000-0000-0000-0000-0000000000a1', 'lower', 'Lower', 2)`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got := layerSlugs(t, pool); len(got) != 2 || got[0] != "default" || got[1] != "lower" {
		t.Errorf("layers after the migration = %v, want [default lower]", got)
	}

	// And back: revert only the rename.
	err = withProvider(pool, migrations.FS, func(p *goose.Provider) error {
		_, err := p.DownTo(ctx, 2)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := layerSlugs(t, pool); len(got) != 2 || got[0] != "upper" || got[1] != "lower" {
		t.Errorf("layers after reverting = %v, want [upper lower]", got)
	}
}

// TestGivingSetsAMap checks the data migration with sets from before sets had a map.
func TestGivingSetsAMap(t *testing.T) {
	ctx := context.Background()
	pool, err := Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := migrate(ctx, pool, migrationsUpTo(t, 16)); err != nil {
		t.Fatal(err)
	}

	// The ids end in the title of the lineup or the number of the set. The items are not in
	// the order of their positions.
	const setup = `
		INSERT INTO users (id, username, password_hash) VALUES ('00000000-0000-0000-0000-000000000001', 'alice', 'hash');
		INSERT INTO maps (id, slug, name) VALUES
			('00000000-0000-0000-0000-0000000000f1', 'mirage', 'Mirage'),
			('00000000-0000-0000-0000-0000000000f2', 'nuke', 'Nuke');
		INSERT INTO map_layers (map_id, slug, name, position) SELECT id, 'default', 'Default', 1 FROM maps;
		INSERT INTO lineups (id, owner_id, map_id, throw_layer_id, target_layer_id, title, grenade_type, side, technique, strength,
			throw_x, throw_y, target_x, target_y, pitch, yaw)
		SELECT ('00000000-0000-0000-0000-0000000000' || v.title)::uuid, '00000000-0000-0000-0000-000000000001', m.id, l.id, l.id,
			v.title, 'smoke', 't', 'standing', 'left_click', 0, 0, 0, 0, 0, 0
		FROM (VALUES ('a1', 'mirage'), ('a2', 'mirage'), ('b1', 'nuke'), ('b2', 'nuke')) v (title, map)
		JOIN maps m ON m.slug = v.map JOIN map_layers l ON l.map_id = m.id;
		INSERT INTO lineup_sets (id, owner_id, name, description, share_token, copied_from_id, copied_from_owner) VALUES
			('00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-000000000001', 'One map', '', NULL, NULL, NULL),
			('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000001', 'Mixed', 'Fast.', repeat('x', 26), gen_random_uuid(), 'bobby'),
			('00000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-000000000001', 'Empty', '', NULL, NULL, NULL),
			('00000000-0000-0000-0000-000000000014', '00000000-0000-0000-0000-000000000001', repeat('n', 120), '', NULL, NULL, NULL);
		INSERT INTO lineup_set_items (set_id, lineup_id, position)
		SELECT ('00000000-0000-0000-0000-0000000000' || v.set)::uuid, ('00000000-0000-0000-0000-0000000000' || v.lineup)::uuid, v.position
		FROM (VALUES
			('11', 'a1', 2), ('11', 'a2', 1),
			('12', 'a1', 4), ('12', 'b1', 3), ('12', 'a2', 2), ('12', 'b2', 1),
			('14', 'a1', 1), ('14', 'b1', 2)) v (set, lineup, position)`
	if _, err := pool.Exec(ctx, setup); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	rows, err := pool.Query(ctx, `
		SELECT concat_ws('|',
			CASE WHEN s.id::text LIKE '00000000-%' THEN right(s.id::text, 2) ELSE 'new' END,
			m.slug, s.name, s.description, s.share_token, s.copied_from_owner,
			(SELECT string_agg(l.title, ',' ORDER BY i.position) FROM lineup_set_items i JOIN lineups l ON l.id = i.lineup_id WHERE i.set_id = s.id))
		FROM lineup_sets s JOIN maps m ON m.id = s.map_id`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []string{
		"11|mirage|One map||a2,a1",
		"12|nuke|Mixed (Nuke)|Fast.|xxxxxxxxxxxxxxxxxxxxxxxxxx|bobby|b2,b1",
		"14|mirage|" + strings.Repeat("n", 111) + " (Mirage)||a1",
		"new|mirage|Mixed (Mirage)|Fast.|a2,a1",
		"new|nuke|" + strings.Repeat("n", 113) + " (Nuke)||b1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("sets after the migration\n got: %q\nwant: %q", got, want)
	}
	var lineups int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM lineups`).Scan(&lineups); err != nil || lineups != 4 {
		t.Errorf("lineups after the migration = %d, %v, want all 4", lineups, err)
	}

	// And back: the sets stay, without a map.
	err = withProvider(pool, migrations.FS, func(p *goose.Provider) error {
		_, err := p.DownTo(ctx, 16)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var sets, items int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lineup_sets), (SELECT count(*) FROM lineup_set_items)`).Scan(&sets, &items); err != nil || sets != 5 || items != 8 {
		t.Errorf("after reverting: %d sets with %d lineups, %v, want 5 with 8", sets, items, err)
	}
}

// TestKeepingOnlyTheFavorites checks the data migration that removes the learning progress.
func TestKeepingOnlyTheFavorites(t *testing.T) {
	ctx := context.Background()
	pool, err := Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := migrate(ctx, pool, migrationsUpTo(t, 17)); err != nil {
		t.Fatal(err)
	}

	// Alice and Bobby have a favorite in each status and one lineup that is none.
	const setup = `
		INSERT INTO users (username, password_hash) VALUES ('alice', 'hash'), ('bobby', 'hash');
		INSERT INTO maps (slug, name) VALUES ('nuke', 'Nuke');
		INSERT INTO map_layers (map_id, slug, name, position) SELECT id, 'default', 'Default', 1 FROM maps;
		INSERT INTO lineups (owner_id, map_id, throw_layer_id, target_layer_id, title, grenade_type, side, technique, strength,
			throw_x, throw_y, target_x, target_y, pitch, yaw)
		SELECT u.id, l.map_id, l.id, l.id, v.title, 'smoke', 't', 'standing', 'left_click', 0, 0, 0, 0, 0, 0
		FROM (VALUES ('a'), ('b'), ('c')) v (title), users u, map_layers l WHERE u.username = 'alice';
		INSERT INTO lineup_progress (user_id, lineup_id, status, favorite, updated_at, repetitions, interval_days, due_on)
		SELECT u.id, l.id, v.status::learning_status, v.favorite, '2026-12-01', v.repetitions, v.repetitions, v.due_on::date
		FROM (VALUES
			('alice', 'a', 'new', true, 0, NULL), ('alice', 'b', 'known', true, 4, '2027-01-01'), ('alice', 'c', 'learning', false, 1, '2027-01-01'),
			('bobby', 'c', 'learning', true, 0, NULL)) v (username, title, status, favorite, repetitions, due_on)
		JOIN users u ON u.username = v.username JOIN lineups l ON l.title = v.title`
	if _, err := pool.Exec(ctx, setup); err != nil {
		t.Fatal(err)
	}
	read := func(query string) []string {
		t.Helper()
		rows, err := pool.Query(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	const schema = `
		SELECT concat_ws(' ', column_name, udt_name, is_nullable, column_default) FROM information_schema.columns WHERE table_name = 'lineup_progress'
		UNION ALL SELECT indexdef FROM pg_indexes WHERE tablename = 'lineup_progress'
		UNION ALL SELECT conname || ' ' || pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid = 'lineup_progress'::regclass
		ORDER BY 1`
	before := read(schema)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	got := read(`SELECT concat_ws(' ', u.username, l.title, f.created_at::date) FROM lineup_favorites f
		JOIN users u ON u.id = f.user_id JOIN lineups l ON l.id = f.lineup_id ORDER BY 1`)
	if want := []string{"alice a 2026-12-01", "alice b 2026-12-01", "bobby c 2026-12-01"}; !slices.Equal(got, want) {
		t.Errorf("favorites after the migration = %q, want %q", got, want)
	}

	// And back: the old schema with the favorites, but without what was learned.
	err = withProvider(pool, migrations.FS, func(p *goose.Provider) error {
		_, err := p.DownTo(ctx, 17)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if after := read(schema); !slices.Equal(after, before) {
		t.Errorf("schema after reverting\n got: %q\nwant: %q", after, before)
	}
	got = read(`SELECT concat_ws(' ', u.username, l.title, p.status, p.favorite, p.repetitions, p.due_on) FROM lineup_progress p
		JOIN users u ON u.id = p.user_id JOIN lineups l ON l.id = p.lineup_id ORDER BY 1`)
	if want := []string{"alice a new t 0", "alice b new t 0", "bobby c new t 0"}; !slices.Equal(got, want) {
		t.Errorf("progress after reverting = %q, want %q", got, want)
	}
}
