package app_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/app"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func envFrom(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

func TestRunServesUntilCancelled(t *testing.T) {
	addr := freeAddr(t)
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "ADDR": addr})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, env, discardLogger()) }()

	var status int
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/readyz")
		if err == nil {
			_ = resp.Body.Close()
			status = resp.StatusCode
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if status != http.StatusOK {
		t.Fatalf("GET /readyz = %d, want %d", status, http.StatusOK)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run() = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after context cancel")
	}
}

func TestRunFailsOnInvalidConfig(t *testing.T) {
	if err := app.Run(context.Background(), envFrom(nil), discardLogger()); err == nil {
		t.Error("Run() without DATABASE_URL = nil, want error")
	}
}

func TestRunFailsWithoutDatabase(t *testing.T) {
	env := envFrom(map[string]string{"DATABASE_URL": "postgres://127.0.0.1:1/db?sslmode=disable&connect_timeout=1"})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.Run(ctx, env, discardLogger()); err == nil {
		t.Error("Run() with unreachable database = nil, want error")
	}
}

func TestRunFailsWhenMigrationsFail(t *testing.T) {
	url := testutil.StartPostgres(t)

	// A foreign table with the name of a migrated table makes the migration fail.
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(context.Background(), "CREATE TABLE users (id int)"); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close(context.Background())

	if err := app.Run(context.Background(), envFrom(map[string]string{"DATABASE_URL": url}), discardLogger()); err == nil {
		t.Error("Run() with failing migrations = nil, want error")
	}
}

func TestRunFailsOnInvalidAddress(t *testing.T) {
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "ADDR": "not-an-address"})
	if err := app.Run(context.Background(), env, discardLogger()); err == nil {
		t.Error("Run() with invalid ADDR = nil, want error")
	}
}
