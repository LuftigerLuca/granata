package db

import (
	"context"
	"fmt"
	"io/fs"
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
