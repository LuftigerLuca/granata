package db

import (
	"context"
	"io/fs"
	"testing"
	"testing/fstest"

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
