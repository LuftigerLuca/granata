package db_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Connect(context.Background(), testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := newPool(t)
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatalf("Migrate() = %v, want nil", err)
	}
	return pool
}

// columns lists "table.column type nullable" for every application table.
func columns(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
		SELECT table_name || '.' || column_name || ' ' || CASE WHEN data_type = 'USER-DEFINED' THEN udt_name ELSE data_type END || ' ' || is_nullable
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func TestMigrateCreatesTheExpectedSchema(t *testing.T) {
	pool := migratedPool(t)

	want := []string{
		"auth_attempts.attempts integer NO",
		"auth_attempts.expires_at timestamp with time zone NO",
		"auth_attempts.key text NO",
		"demo_imports.attempts integer NO",
		"demo_imports.created_at timestamp with time zone NO",
		"demo_imports.file_name text NO",
		"demo_imports.id uuid NO",
		"demo_imports.map_id uuid YES",
		"demo_imports.owner_id uuid NO",
		"demo_imports.problem demo_problem YES",
		"demo_imports.received bigint NO",
		"demo_imports.rounds integer YES",
		"demo_imports.size bigint NO",
		"demo_imports.status demo_status NO",
		"demo_imports.updated_at timestamp with time zone NO",
		"demo_rounds.demo_id uuid NO",
		"demo_rounds.end_tick integer NO",
		"demo_rounds.freeze_end_tick integer NO",
		"demo_rounds.number integer NO",
		"demo_rounds.planted_layer_id uuid YES",
		"demo_rounds.planted_tick integer YES",
		"demo_rounds.planted_x double precision YES",
		"demo_rounds.planted_y double precision YES",
		"demo_rounds.planted_z double precision YES",
		"demo_rounds.players jsonb NO",
		"demo_rounds.start_tick integer NO",
		"demo_throws.demo_id uuid NO",
		"demo_throws.grenade_type grenade_type NO",
		"demo_throws.id uuid NO",
		"demo_throws.path ARRAY NO",
		"demo_throws.pitch double precision NO",
		"demo_throws.player text NO",
		"demo_throws.player_id integer YES",
		"demo_throws.round integer NO",
		"demo_throws.side team_side NO",
		"demo_throws.strength throw_strength NO",
		"demo_throws.target_layer_id uuid NO",
		"demo_throws.target_x double precision NO",
		"demo_throws.target_y double precision NO",
		"demo_throws.target_z double precision NO",
		"demo_throws.technique throw_technique NO",
		"demo_throws.throw_layer_id uuid NO",
		"demo_throws.throw_x double precision NO",
		"demo_throws.throw_y double precision NO",
		"demo_throws.throw_z double precision NO",
		"demo_throws.tick integer NO",
		"demo_throws.yaw double precision NO",
		"invitations.code_hash text NO",
		"invitations.created_at timestamp with time zone NO",
		"invitations.created_by uuid YES",
		"invitations.expires_at timestamp with time zone NO",
		"invitations.id uuid NO",
		"invitations.used_at timestamp with time zone YES",
		"invitations.used_by uuid YES",
		"password_resets.expires_at timestamp with time zone NO",
		"password_resets.token_hash text NO",
		"password_resets.user_id uuid NO",
		"sessions.created_at timestamp with time zone NO",
		"sessions.expires_at timestamp with time zone NO",
		"sessions.id uuid NO",
		"sessions.token_hash text NO",
		"sessions.user_id uuid NO",
		"users.blocked_at timestamp with time zone YES",
		"users.created_at timestamp with time zone NO",
		"users.id uuid NO",
		"users.is_admin boolean NO",
		"users.last_active_at timestamp with time zone NO",
		"users.news_since timestamp with time zone NO",
		"users.password_hash text NO",
		"users.username text NO",
		"map_layers.altitude_max double precision YES",
		"map_layers.altitude_min double precision YES",
		"map_layers.id uuid NO",
		"map_layers.map_id uuid NO",
		"map_layers.name text NO",
		"map_layers.position integer NO",
		"map_layers.radar_height integer YES",
		"map_layers.radar_image_path text YES",
		"map_layers.radar_origin_x double precision YES",
		"map_layers.radar_origin_y double precision YES",
		"map_layers.radar_scale double precision YES",
		"map_layers.radar_width integer YES",
		"map_layers.slug text NO",
		"maps.active boolean NO",
		"maps.id uuid NO",
		"maps.name text NO",
		"maps.slug text NO",
		"maps.sort_order integer NO",
		"lineups.copied_from_id uuid YES",
		"lineups.copied_from_owner text YES",
		"lineups.created_at timestamp with time zone NO",
		"lineups.description text NO",
		"lineups.grenade_type grenade_type NO",
		"lineups.id uuid NO",
		"lineups.map_id uuid NO",
		"lineups.owner_id uuid NO",
		"lineups.pitch double precision NO",
		"lineups.share_token text YES",
		"lineups.side team_side NO",
		"lineups.strength throw_strength NO",
		"lineups.target_layer_id uuid NO",
		"lineups.target_x double precision NO",
		"lineups.target_y double precision NO",
		"lineups.target_z double precision YES",
		"lineups.technique throw_technique NO",
		"lineups.throw_layer_id uuid NO",
		"lineups.throw_x double precision NO",
		"lineups.throw_y double precision NO",
		"lineups.throw_z double precision YES",
		"lineups.title text NO",
		"lineups.updated_at timestamp with time zone NO",
		"lineups.yaw double precision NO",
		"lineup_media.caption text NO",
		"lineup_media.created_at timestamp with time zone NO",
		"lineup_media.id uuid NO",
		"lineup_media.kind media_kind NO",
		"lineup_media.lineup_id uuid NO",
		"lineup_media.position integer NO",
		"lineup_media.storage_path text NO",
		"lineup_favorites.created_at timestamp with time zone NO",
		"lineup_favorites.lineup_id uuid NO",
		"lineup_favorites.user_id uuid NO",
		"lineup_set_items.lineup_id uuid NO",
		"lineup_set_items.map_id uuid NO",
		"lineup_set_items.position integer NO",
		"lineup_set_items.set_id uuid NO",
		"lineup_sets.copied_from_id uuid YES",
		"lineup_sets.copied_from_owner text YES",
		"lineup_sets.created_at timestamp with time zone NO",
		"lineup_sets.description text NO",
		"lineup_sets.id uuid NO",
		"lineup_sets.map_id uuid NO",
		"lineup_sets.name text NO",
		"lineup_sets.owner_id uuid NO",
		"lineup_sets.share_token text YES",
		"lineup_sets.updated_at timestamp with time zone NO",
		"lineup_tags.lineup_id uuid NO",
		"lineup_tags.tag_id uuid NO",
		"strat_lineups.lineup_id uuid NO",
		"strat_lineups.map_id uuid NO",
		"strat_lineups.strat_id uuid NO",
		"strats.copied_from_owner text YES",
		"strats.created_at timestamp with time zone NO",
		"strats.description text NO",
		"strats.id uuid NO",
		"strats.map_id uuid NO",
		"strats.name text NO",
		"strats.owner_id uuid NO",
		"strats.plan jsonb NO",
		"strats.side team_side NO",
		"strats.updated_at timestamp with time zone NO",
		"strats.version integer NO",
		"tags.id uuid NO",
		"tags.name text NO",
	}
	slices.Sort(want)
	if got := columns(t, pool); !slices.Equal(got, want) {
		t.Errorf("schema mismatch\n got: %q\nwant: %q", got, want)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	pool := migratedPool(t)
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Errorf("second Migrate() = %v, want nil", err)
	}
}

func TestRollbackRemovesAllTables(t *testing.T) {
	pool := migratedPool(t)

	if err := db.Rollback(context.Background(), pool); err != nil {
		t.Fatalf("Rollback() = %v, want nil", err)
	}
	if got := columns(t, pool); len(got) != 0 {
		t.Errorf("tables left after rollback: %q", got)
	}
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func TestConstraints(t *testing.T) {
	pool := migratedPool(t)
	mustExec(t, pool, `INSERT INTO users (id, username, password_hash) VALUES ('00000000-0000-0000-0000-000000000001', 'alice', 'hash')`)
	mustExec(t, pool, `INSERT INTO maps (id, slug, name) VALUES ('00000000-0000-0000-0000-0000000000a1', 'testmap', 'Test map')`)
	mustExec(t, pool, `INSERT INTO map_layers (map_id, slug, name, position) VALUES ('00000000-0000-0000-0000-0000000000a1', 'main', 'Main', 1)`)

	const layer = `INSERT INTO map_layers (map_id, slug, name, position, altitude_min, altitude_max, radar_image_path, radar_width, radar_height, radar_origin_x, radar_origin_y, radar_scale)
		VALUES ('00000000-0000-0000-0000-0000000000a1', %s)`

	tests := []struct {
		name       string
		sql        string
		constraint string
		code       string
	}{
		{
			name:       "username is unique",
			sql:        `INSERT INTO users (username, password_hash) VALUES ('alice', 'hash')`,
			constraint: "users_username_key",
			code:       "23505",
		},
		{
			name:       "username must be lowercase",
			sql:        `INSERT INTO users (username, password_hash) VALUES ('Bobby', 'hash')`,
			constraint: "users_username_lowercase",
			code:       "23514",
		},
		{
			name:       "username has a minimum length",
			sql:        `INSERT INTO users (username, password_hash) VALUES ('ab', 'hash')`,
			constraint: "users_username_length",
			code:       "23514",
		},
		{
			name:       "invitation code hash is unique",
			sql:        `INSERT INTO invitations (code_hash, expires_at) VALUES ('c1', now()), ('c1', now())`,
			constraint: "invitations_code_hash_key",
			code:       "23505",
		},
		{
			name:       "invitation used_by needs used_at",
			sql:        `INSERT INTO invitations (code_hash, expires_at, used_by) VALUES ('c2', now(), '00000000-0000-0000-0000-000000000001')`,
			constraint: "invitations_used_consistent",
			code:       "23514",
		},
		{
			name:       "invitation creator must exist",
			sql:        `INSERT INTO invitations (code_hash, expires_at, created_by) VALUES ('c3', now(), '00000000-0000-0000-0000-0000000000ff')`,
			constraint: "invitations_created_by_fkey",
			code:       "23503",
		},
		{
			name:       "session token hash is unique",
			sql:        `INSERT INTO sessions (token_hash, user_id, expires_at) SELECT 't1', id, now() + interval '1 day' FROM users, generate_series(1, 2)`,
			constraint: "sessions_token_hash_key",
			code:       "23505",
		},
		{
			name:       "session must expire after creation",
			sql:        `INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES ('t2', '00000000-0000-0000-0000-000000000001', now(), now() - interval '1 day')`,
			constraint: "sessions_expiry_after_creation",
			code:       "23514",
		},
		{
			name:       "map slug is unique",
			sql:        `INSERT INTO maps (slug, name) VALUES ('testmap', 'Again')`,
			constraint: "maps_slug_key",
			code:       "23505",
		},
		{
			name:       "map slug has a format",
			sql:        `INSERT INTO maps (slug, name) VALUES ('Bad Slug', 'Bad')`,
			constraint: "maps_slug_format",
			code:       "23514",
		},
		{
			name:       "map name is not empty",
			sql:        `INSERT INTO maps (slug, name) VALUES ('nameless', '')`,
			constraint: "maps_name_not_empty",
			code:       "23514",
		},
		{
			name:       "layer slug is unique within a map",
			sql:        fmt.Sprintf(layer, `'main', 'Again', 2, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_map_slug_key",
			code:       "23505",
		},
		{
			name:       "layer position is unique within a map",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 1, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_map_position_key",
			code:       "23505",
		},
		{
			name:       "layer slug has a format",
			sql:        fmt.Sprintf(layer, `'Bad Slug', 'Bad', 2, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_slug_format",
			code:       "23514",
		},
		{
			name:       "layer name is not empty",
			sql:        fmt.Sprintf(layer, `'other', '', 2, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_name_not_empty",
			code:       "23514",
		},
		{
			name:       "layer altitude range must be ordered",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 2, 10, -10, NULL, NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_altitude_order",
			code:       "23514",
		},
		{
			name:       "layer radar needs all of its columns",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 2, NULL, NULL, '/radar.webp', NULL, NULL, NULL, NULL, NULL`),
			constraint: "map_layers_radar_complete",
			code:       "23514",
		},
		{
			name:       "layer radar columns must not be set without an image",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 2, NULL, NULL, NULL, 1024, 1024, 0, 0, 1`),
			constraint: "map_layers_radar_complete",
			code:       "23514",
		},
		{
			name:       "layer radar scale must be positive",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 2, NULL, NULL, '/radar.webp', 1024, 1024, 0, 0, 0`),
			constraint: "map_layers_radar_complete",
			code:       "23514",
		},
		{
			name:       "layer radar size must be positive",
			sql:        fmt.Sprintf(layer, `'other', 'Other', 2, NULL, NULL, '/radar.webp', 0, 1024, 0, 0, 1`),
			constraint: "map_layers_radar_complete",
			code:       "23514",
		},
		{
			name:       "layer map must exist",
			sql:        `INSERT INTO map_layers (map_id, slug, name, position) VALUES ('00000000-0000-0000-0000-0000000000ff', 'main', 'Main', 1)`,
			constraint: "map_layers_map_id_fkey",
			code:       "23503",
		},
		{
			name:       "strat name is not blank",
			sql:        `INSERT INTO strats (owner_id, map_id, side, name, description, plan) VALUES ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a1', 't', ' ', '', '{"phases":[]}')`,
			constraint: "strats_name_not_blank",
			code:       "23514",
		},
		{
			name:       "strat name has a maximum length",
			sql:        `INSERT INTO strats (owner_id, map_id, side, name, description, plan) VALUES ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a1', 't', repeat('x', 121), '', '{"phases":[]}')`,
			constraint: "strats_name_length",
			code:       "23514",
		},
		{
			name:       "strat description has a maximum length",
			sql:        `INSERT INTO strats (owner_id, map_id, side, name, description, plan) VALUES ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a1', 't', 'x', repeat('x', 4001), '{"phases":[]}')`,
			constraint: "strats_description_length",
			code:       "23514",
		},
		{
			name:       "strat plan has phases",
			sql:        `INSERT INTO strats (owner_id, map_id, side, name, description, plan) VALUES ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a1', 't', 'x', '', '{}')`,
			constraint: "strats_plan_has_phases",
			code:       "23514",
		},
		{
			name:       "session user must exist",
			sql:        `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ('t3', '00000000-0000-0000-0000-0000000000ff', now() + interval '1 day')`,
			constraint: "sessions_user_id_fkey",
			code:       "23503",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(context.Background(), tt.sql)

			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) {
				t.Fatalf("error = %v, want a postgres error", err)
			}
			if pgErr.Code != tt.code || pgErr.ConstraintName != tt.constraint {
				t.Errorf("error = %s on %q, want %s on %q", pgErr.Code, pgErr.ConstraintName, tt.code, tt.constraint)
			}
		})
	}
}

func TestDeletingAUserCleansUpItsData(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	mustExec(t, pool, `INSERT INTO users (id, username, password_hash) VALUES ('00000000-0000-0000-0000-000000000001', 'alice', 'hash')`)
	mustExec(t, pool, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ('t1', '00000000-0000-0000-0000-000000000001', now() + interval '1 day')`)
	mustExec(t, pool, `INSERT INTO invitations (code_hash, expires_at, created_by) VALUES ('c1', now(), '00000000-0000-0000-0000-000000000001')`)

	mustExec(t, pool, `DELETE FROM users`)

	var sessions int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions`).Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 0 {
		t.Errorf("sessions after deleting the user = %d, want 0", sessions)
	}

	var createdBy *string
	if err := pool.QueryRow(ctx, `SELECT created_by::text FROM invitations WHERE code_hash = 'c1'`).Scan(&createdBy); err != nil {
		t.Fatal(err)
	}
	if createdBy != nil {
		t.Errorf("invitation created_by after deleting the user = %q, want NULL", *createdBy)
	}
}

func TestDeletingAMapDeletesItsLayers(t *testing.T) {
	pool := migratedPool(t)
	mustExec(t, pool, `INSERT INTO maps (id, slug, name) VALUES ('00000000-0000-0000-0000-0000000000a1', 'testmap', 'Test map')`)
	mustExec(t, pool, `INSERT INTO map_layers (map_id, slug, name, position) VALUES ('00000000-0000-0000-0000-0000000000a1', 'main', 'Main', 1)`)

	mustExec(t, pool, `DELETE FROM maps`)

	var layers int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM map_layers`).Scan(&layers); err != nil {
		t.Fatal(err)
	}
	if layers != 0 {
		t.Errorf("layers after deleting the map = %d, want 0", layers)
	}
}
