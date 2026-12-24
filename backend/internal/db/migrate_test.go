package db_test

import (
	"context"
	"errors"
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
		SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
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
		"invitations.code_hash text NO",
		"invitations.created_at timestamp with time zone NO",
		"invitations.created_by uuid YES",
		"invitations.expires_at timestamp with time zone NO",
		"invitations.id uuid NO",
		"invitations.used_at timestamp with time zone YES",
		"invitations.used_by uuid YES",
		"sessions.created_at timestamp with time zone NO",
		"sessions.expires_at timestamp with time zone NO",
		"sessions.id uuid NO",
		"sessions.token_hash text NO",
		"sessions.user_id uuid NO",
		"users.created_at timestamp with time zone NO",
		"users.id uuid NO",
		"users.password_hash text NO",
		"users.username text NO",
	}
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
