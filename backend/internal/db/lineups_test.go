package db_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
)

const (
	owner           = "00000000-0000-0000-0000-0000000000a0"
	mapA            = "00000000-0000-0000-0000-0000000000a1"
	mapB            = "00000000-0000-0000-0000-0000000000a2"
	layerA1         = "00000000-0000-0000-0000-000000000a11"
	layerA2         = "00000000-0000-0000-0000-000000000a12"
	layerB1         = "00000000-0000-0000-0000-000000000b11"
	lineupID        = "00000000-0000-0000-0000-00000000c001"
	unknownID       = "00000000-0000-0000-0000-0000000000ff"
	invalidEnumCode = "22P02"
)

// lineupPool is a migrated database with a user, two maps and their layers.
func lineupPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := migratedPool(t)
	for _, stmt := range []string{
		fmt.Sprintf(`INSERT INTO users (id, username, password_hash) VALUES ('%s', 'alice', 'hash')`, owner),
		fmt.Sprintf(`INSERT INTO maps (id, slug, name) VALUES ('%s', 'map_a', 'Map A'), ('%s', 'map_b', 'Map B')`, mapA, mapB),
		fmt.Sprintf(`INSERT INTO map_layers (id, map_id, slug, name, position) VALUES
			('%s', '%s', 'default', 'Default', 1), ('%s', '%s', 'lower', 'Lower', 2), ('%s', '%s', 'default', 'Default', 1)`,
			layerA1, mapA, layerA2, mapA, layerB1, mapB),
	} {
		mustExec(t, pool, stmt)
	}
	return pool
}

// lineupSQL is an INSERT of a valid lineup, with the given columns replaced.
func lineupSQL(overrides map[string]string) string {
	columns := map[string]string{
		"id":              "'" + lineupID + "'",
		"owner_id":        "'" + owner + "'",
		"map_id":          "'" + mapA + "'",
		"throw_layer_id":  "'" + layerA1 + "'",
		"target_layer_id": "'" + layerA1 + "'",
		"title":           "'Window smoke'",
		"grenade_type":    "'smoke'",
		"side":            "'t'",
		"technique":       "'jump'",
		"strength":        "'left_click'",
		"throw_x":         "100", "throw_y": "200", "throw_z": "10",
		"target_x": "-300", "target_y": "400", "target_z": "0",
		"pitch": "-12.5", "yaw": "90",
	}
	for k, v := range overrides {
		columns[k] = v
	}
	names := make([]string, 0, len(columns))
	for k := range columns {
		names = append(names, k)
	}
	sort.Strings(names)
	values := make([]string, len(names))
	for i, k := range names {
		values[i] = columns[k]
	}
	return fmt.Sprintf("INSERT INTO lineups (%s) VALUES (%s)", strings.Join(names, ", "), strings.Join(values, ", "))
}

func expectPgError(t *testing.T, err error, code, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("error = %v, want a postgres error", err)
	}
	if pgErr.Code != code || pgErr.ConstraintName != constraint {
		t.Errorf("error = %s on %q (%s), want %s on %q", pgErr.Code, pgErr.ConstraintName, pgErr.Message, code, constraint)
	}
}

func TestTheEnumsHaveTheirValues(t *testing.T) {
	pool := migratedPool(t)
	want := map[string][]string{
		"grenade_type":    {"smoke", "flash", "molotov", "he"},
		"team_side":       {"t", "ct"},
		"throw_technique": {"standing", "walk", "run", "jump", "run_jump", "crouch"},
		"throw_strength":  {"left_click", "right_click", "both_clicks"},
		"media_kind":      {"image", "video"},
	}

	for name, values := range want {
		rows, err := pool.Query(context.Background(),
			`SELECT e.enumlabel FROM pg_enum e JOIN pg_type t ON t.oid = e.enumtypid WHERE t.typname = $1 ORDER BY e.enumsortorder`, name)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var label string
			if err := rows.Scan(&label); err != nil {
				t.Fatal(err)
			}
			got = append(got, label)
		}
		rows.Close()
		if !slices.Equal(got, values) {
			t.Errorf("%s = %v, want %v", name, got, values)
		}
	}
}

func TestRollbackAlsoRemovesTheEnumTypes(t *testing.T) {
	pool := migratedPool(t)
	enums := `SELECT count(*) FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE t.typtype = 'e' AND n.nspname = 'public'`
	if got := count(t, pool, enums); got != 9 {
		t.Fatalf("enum types after migrating = %d, want 9", got)
	}

	if err := db.Rollback(context.Background(), pool); err != nil {
		t.Fatal(err)
	}

	if got := count(t, pool, enums); got != 0 {
		t.Errorf("enum types after rolling back = %d, want 0", got)
	}
}

func TestEveryEnumValueCanBeStored(t *testing.T) {
	pool := lineupPool(t)
	values := map[string][]string{
		"grenade_type": {"smoke", "flash", "molotov", "he"},
		"side":         {"t", "ct"},
		"technique":    {"standing", "walk", "run", "jump", "run_jump", "crouch"},
		"strength":     {"left_click", "right_click", "both_clicks"},
	}
	for column, list := range values {
		for _, v := range list {
			mustExec(t, pool, `DELETE FROM lineups`)
			mustExec(t, pool, lineupSQL(map[string]string{column: "'" + v + "'"}))
		}
	}
}

func TestLineupConstraints(t *testing.T) {
	pool := lineupPool(t)

	tests := []struct {
		name       string
		overrides  map[string]string
		code       string
		constraint string
	}{
		{"unknown grenade type", map[string]string{"grenade_type": "'decoy'"}, invalidEnumCode, ""},
		{"unknown side", map[string]string{"side": "'both'"}, invalidEnumCode, ""},
		{"unknown technique", map[string]string{"technique": "'flying'"}, invalidEnumCode, ""},
		{"unknown strength", map[string]string{"strength": "'gentle'"}, invalidEnumCode, ""},
		{"blank title", map[string]string{"title": "'   '"}, "23514", "lineups_title_not_blank"},
		{"empty title", map[string]string{"title": "''"}, "23514", "lineups_title_not_blank"},
		{"title too long", map[string]string{"title": "repeat('a', 121)"}, "23514", "lineups_title_length"},
		{"description too long", map[string]string{"description": "repeat('a', 4001)"}, "23514", "lineups_description_length"},
		{"throw x is NaN", map[string]string{"throw_x": "'NaN'"}, "23514", "lineups_coordinates_sane"},
		{"throw y is infinite", map[string]string{"throw_y": "'Infinity'"}, "23514", "lineups_coordinates_sane"},
		{"throw z too large", map[string]string{"throw_z": "100001"}, "23514", "lineups_coordinates_sane"},
		{"target x too small", map[string]string{"target_x": "-100001"}, "23514", "lineups_coordinates_sane"},
		{"target y is NaN", map[string]string{"target_y": "'NaN'"}, "23514", "lineups_coordinates_sane"},
		{"target z is infinite", map[string]string{"target_z": "'-Infinity'"}, "23514", "lineups_coordinates_sane"},
		{"an unknown altitude does not hide a bad x", map[string]string{"throw_z": "NULL", "throw_x": "'NaN'"}, "23514", "lineups_coordinates_sane"},
		{"pitch above 90", map[string]string{"pitch": "90.5"}, "23514", "lineups_pitch_range"},
		{"pitch below -90", map[string]string{"pitch": "-91"}, "23514", "lineups_pitch_range"},
		{"pitch is NaN", map[string]string{"pitch": "'NaN'"}, "23514", "lineups_pitch_range"},
		{"yaw above 180", map[string]string{"yaw": "180.5"}, "23514", "lineups_yaw_range"},
		{"yaw below -180", map[string]string{"yaw": "-181"}, "23514", "lineups_yaw_range"},
		{"owner must exist", map[string]string{"owner_id": "'" + unknownID + "'"}, "23503", "lineups_owner_id_fkey"},
		{"map must exist", map[string]string{"map_id": "'" + unknownID + "'"}, "23503", "lineups_map_id_fkey"},
		{"throw layer must belong to the map", map[string]string{"throw_layer_id": "'" + layerB1 + "'"}, "23503", "lineups_throw_layer_fkey"},
		{"target layer must belong to the map", map[string]string{"target_layer_id": "'" + layerB1 + "'"}, "23503", "lineups_target_layer_fkey"},
		{"layer must exist", map[string]string{"throw_layer_id": "'" + unknownID + "'"}, "23503", "lineups_throw_layer_fkey"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), lineupSQL(tt.overrides))
			expectPgError(t, err, tt.code, tt.constraint)
		})
	}

	t.Run("the boundaries themselves are valid", func(t *testing.T) {
		for i, o := range []map[string]string{
			{"pitch": "90"}, {"pitch": "-90"}, {"yaw": "180"}, {"yaw": "-180"},
			{"title": "repeat('a', 120)"}, {"description": "repeat('a', 4000)"},
			{"throw_x": "100000"}, {"target_z": "-100000"},
			{"throw_z": "NULL", "target_z": "NULL"},                                         // the altitude is not known
			{"throw_layer_id": "'" + layerA1 + "'", "target_layer_id": "'" + layerA2 + "'"}, // a throw between the layers
		} {
			mustExec(t, pool, `DELETE FROM lineups`)
			if _, err := pool.Exec(context.Background(), lineupSQL(o)); err != nil {
				t.Errorf("case %d (%v): %v", i, o, err)
			}
		}
	})
}

func TestTagConstraints(t *testing.T) {
	pool := lineupPool(t)
	mustExec(t, pool, `INSERT INTO tags (name) VALUES ('a-execute')`)

	tests := []struct {
		name, tagName, constraint, code string
	}{
		{"the name is unique", "a-execute", "tags_name_key", "23505"},
		{"no capital letters", "Retake", "tags_name_format", "23514"},
		{"no leading hyphen", "-retake", "tags_name_format", "23514"},
		{"no trailing space", "retake ", "tags_name_format", "23514"},
		{"no special characters", "re$take", "tags_name_format", "23514"},
		{"not empty", "", "tags_name_format", "23514"},
		{"at most 32 characters", strings.Repeat("a", 33), "tags_name_format", "23514"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), `INSERT INTO tags (name) VALUES ($1)`, tt.tagName)
			expectPgError(t, err, tt.code, tt.constraint)
		})
	}

	for _, ok := range []string{"a", "b site", "mid_doors", "a1", strings.Repeat("a", 32)} {
		if _, err := pool.Exec(context.Background(), `INSERT INTO tags (name) VALUES ($1)`, ok); err != nil {
			t.Errorf("tag %q: %v", ok, err)
		}
	}
}

func TestLineupTagAndMediaConstraints(t *testing.T) {
	pool := lineupPool(t)
	mustExec(t, pool, lineupSQL(nil))
	mustExec(t, pool, `INSERT INTO tags (id, name) VALUES ('00000000-0000-0000-0000-00000000d001', 'a-execute')`)
	mustExec(t, pool, fmt.Sprintf(`INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ('%s', '00000000-0000-0000-0000-00000000d001')`, lineupID))
	mustExec(t, pool, fmt.Sprintf(`INSERT INTO lineup_media (lineup_id, kind, storage_path, position) VALUES ('%s', 'image', 'lineups/1.webp', 1)`, lineupID))

	media := func(values string) string {
		return fmt.Sprintf(`INSERT INTO lineup_media (lineup_id, kind, storage_path, caption, position) VALUES (%s)`, values)
	}
	tests := []struct {
		name, sql, constraint, code string
	}{
		{"a tag is attached once", fmt.Sprintf(`INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ('%s', '00000000-0000-0000-0000-00000000d001')`, lineupID), "lineup_tags_pkey", "23505"},
		{"the tag must exist", fmt.Sprintf(`INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ('%s', '%s')`, lineupID, unknownID), "lineup_tags_tag_id_fkey", "23503"},
		{"the lineup of a tag must exist", fmt.Sprintf(`INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ('%s', '00000000-0000-0000-0000-00000000d001')`, unknownID), "lineup_tags_lineup_id_fkey", "23503"},
		{"the position of media is unique per lineup", media(fmt.Sprintf(`'%s', 'image', 'lineups/2.webp', '', 1`, lineupID)), "lineup_media_lineup_position_key", "23505"},
		{"the position starts at 1", media(fmt.Sprintf(`'%s', 'image', 'lineups/2.webp', '', 0`, lineupID)), "lineup_media_position_positive", "23514"},
		{"the path is not empty", media(fmt.Sprintf(`'%s', 'image', '', '', 2`, lineupID)), "lineup_media_path_not_empty", "23514"},
		{"the caption is at most 200 characters", media(fmt.Sprintf(`'%s', 'image', 'lineups/2.webp', repeat('a', 201), 2`, lineupID)), "lineup_media_caption_length", "23514"},
		{"the kind is known", media(fmt.Sprintf(`'%s', 'audio', 'lineups/2.webp', '', 2`, lineupID)), "", invalidEnumCode},
		{"the lineup of media must exist", media(fmt.Sprintf(`'%s', 'image', 'lineups/2.webp', '', 2`, unknownID)), "lineup_media_lineup_id_fkey", "23503"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), tt.sql)
			expectPgError(t, err, tt.code, tt.constraint)
		})
	}

	t.Run("a video is valid media", func(t *testing.T) {
		mustExec(t, pool, media(fmt.Sprintf(`'%s', 'video', 'lineups/2.mp4', 'Full throw', 2`, lineupID)))
	})
}

func TestDeletingCleansUpOrProtects(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) *pgxpool.Pool {
		pool := lineupPool(t)
		mustExec(t, pool, lineupSQL(nil))
		mustExec(t, pool, `INSERT INTO tags (id, name) VALUES ('00000000-0000-0000-0000-00000000d001', 'a-execute')`)
		mustExec(t, pool, fmt.Sprintf(`INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ('%s', '00000000-0000-0000-0000-00000000d001')`, lineupID))
		mustExec(t, pool, fmt.Sprintf(`INSERT INTO lineup_media (lineup_id, kind, storage_path, position) VALUES ('%s', 'image', 'lineups/1.webp', 1)`, lineupID))
		return pool
	}
	counts := func(t *testing.T, pool *pgxpool.Pool) (lineups, links, media, tags int) {
		return count(t, pool, `SELECT count(*) FROM lineups`), count(t, pool, `SELECT count(*) FROM lineup_tags`),
			count(t, pool, `SELECT count(*) FROM lineup_media`), count(t, pool, `SELECT count(*) FROM tags`)
	}

	t.Run("a lineup takes its tag links and media with it, but not the tags", func(t *testing.T) {
		pool := setup(t)
		mustExec(t, pool, `DELETE FROM lineups`)
		if l, links, m, tg := counts(t, pool); l != 0 || links != 0 || m != 0 || tg != 1 {
			t.Errorf("lineups, links, media, tags = %d, %d, %d, %d, want 0, 0, 0, 1", l, links, m, tg)
		}
	})

	t.Run("a tag only loses its links", func(t *testing.T) {
		pool := setup(t)
		mustExec(t, pool, `DELETE FROM tags`)
		if l, links, m, tg := counts(t, pool); l != 1 || links != 0 || m != 1 || tg != 0 {
			t.Errorf("lineups, links, media, tags = %d, %d, %d, %d, want 1, 0, 1, 0", l, links, m, tg)
		}
	})

	t.Run("deleting a user deletes the lineups", func(t *testing.T) {
		pool := setup(t)
		mustExec(t, pool, `DELETE FROM users`)
		if l, links, m, _ := counts(t, pool); l != 0 || links != 0 || m != 0 {
			t.Errorf("lineups, links, media = %d, %d, %d, want 0, 0, 0", l, links, m)
		}
	})

	t.Run("a map with lineups cannot be deleted", func(t *testing.T) {
		pool := setup(t)
		_, err := pool.Exec(ctx, `DELETE FROM maps WHERE id = $1`, mapA)
		expectPgError(t, err, "23503", "lineups_map_id_fkey")
	})

	t.Run("a layer used by a lineup cannot be deleted", func(t *testing.T) {
		pool := setup(t)
		_, err := pool.Exec(ctx, `DELETE FROM map_layers WHERE id = $1`, layerA1)
		expectPgError(t, err, "23503", "lineups_throw_layer_fkey")
	})

	t.Run("a layer that no lineup uses can be deleted", func(t *testing.T) {
		pool := setup(t)
		mustExec(t, pool, fmt.Sprintf(`DELETE FROM map_layers WHERE id = '%s'`, layerA2))
	})
}
