package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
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

// startServer runs the backend and returns its base URL and a stop function
// that waits for the shutdown.
func startServer(t *testing.T, env map[string]string) (string, func()) {
	t.Helper()
	addr := freeAddr(t)
	env["ADDR"] = addr

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, envFrom(env), discardLogger()) }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			return "http://" + addr, func() {
				cancel()
				select {
				case err := <-done:
					if err != nil {
						t.Errorf("Run() = %v, want nil", err)
					}
				case <-time.After(10 * time.Second):
					t.Error("Run did not return after context cancel")
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	t.Fatal("the server did not come up")
	return "", nil
}

func TestRunServesUntilCancelled(t *testing.T) {
	base, stop := startServer(t, map[string]string{"DATABASE_URL": testutil.StartPostgres(t)})
	defer stop()

	resp, err := http.Get(base + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /readyz = %d, want %d", resp.StatusCode, http.StatusOK)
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

// brokenMigrations returns the URL of a database in which a foreign table makes
// the migrations fail.
func brokenMigrations(t *testing.T) string {
	t.Helper()
	url := testutil.StartPostgres(t)
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	if _, err := conn.Exec(context.Background(), "CREATE TABLE users (id int)"); err != nil {
		t.Fatal(err)
	}
	return url
}

func TestRunFailsWhenMigrationsFail(t *testing.T) {
	env := envFrom(map[string]string{"DATABASE_URL": brokenMigrations(t)})
	if err := app.Run(context.Background(), env, discardLogger()); err == nil {
		t.Error("Run() with failing migrations = nil, want error")
	}
}

func TestRunFailsWhenSeedingFails(t *testing.T) {
	ctx := context.Background()
	url := testutil.StartPostgres(t)
	env := envFrom(map[string]string{"DATABASE_URL": url})

	// Migrate once (Invite does that), then make every insert into maps fail.
	if err := app.Invite(ctx, env, io.Discard, discardLogger()); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	for _, stmt := range []string{
		`CREATE FUNCTION refuse_maps() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`,
		`CREATE TRIGGER refuse BEFORE INSERT OR UPDATE ON maps FOR EACH ROW EXECUTE FUNCTION refuse_maps()`,
	} {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}

	if err := app.Run(ctx, env, discardLogger()); err == nil {
		t.Error("Run() with a failing seed = nil, want error")
	}
}

func TestRunFailsOnInvalidAddress(t *testing.T) {
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "ADDR": "not-an-address"})
	if err := app.Run(context.Background(), env, discardLogger()); err == nil {
		t.Error("Run() with invalid ADDR = nil, want error")
	}
}

func TestInvitePrintsACode(t *testing.T) {
	var out bytes.Buffer
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t)})

	if err := app.Invite(context.Background(), env, &out, discardLogger()); err != nil {
		t.Fatal(err)
	}
	if code := strings.TrimSpace(out.String()); len(code) != 43 {
		t.Errorf("printed %q, want a 43 character code", out.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed pipe") }

func TestInviteFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("invalid config", func(t *testing.T) {
		if err := app.Invite(ctx, envFrom(nil), io.Discard, discardLogger()); err == nil {
			t.Error("Invite() without DATABASE_URL = nil, want error")
		}
	})

	t.Run("the invitation cannot be stored", func(t *testing.T) {
		url := testutil.StartPostgres(t)
		env := envFrom(map[string]string{"DATABASE_URL": url})
		// Migrate once, then make every insert into invitations fail.
		if err := app.Invite(ctx, env, io.Discard, discardLogger()); err != nil {
			t.Fatal(err)
		}
		conn, err := pgx.Connect(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close(ctx) }()
		for _, stmt := range []string{
			`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`,
			`CREATE TRIGGER refuse BEFORE INSERT ON invitations FOR EACH ROW EXECUTE FUNCTION refuse()`,
		} {
			if _, err := conn.Exec(ctx, stmt); err != nil {
				t.Fatal(err)
			}
		}
		if err := app.Invite(ctx, env, io.Discard, discardLogger()); err == nil {
			t.Error("Invite() with a refusing table = nil, want error")
		}
	})

	t.Run("the code cannot be printed", func(t *testing.T) {
		env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t)})
		if err := app.Invite(ctx, env, failingWriter{}, discardLogger()); err == nil {
			t.Error("Invite() with a failing writer = nil, want error")
		}
	})
}

func TestExecute(t *testing.T) {
	ctx := context.Background()

	t.Run("invite prints a code", func(t *testing.T) {
		var out bytes.Buffer
		env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t)})
		if err := app.Execute(ctx, []string{"invite"}, env, &out, discardLogger()); err != nil || out.Len() == 0 {
			t.Errorf("Execute(invite) = %v, output %q", err, out.String())
		}
	})

	t.Run("no argument starts the server", func(t *testing.T) {
		// Without DATABASE_URL the server stops right away, which proves it was started.
		err := app.Execute(ctx, nil, envFrom(nil), io.Discard, discardLogger())
		if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
			t.Errorf("Execute() = %v, want the config error of Run", err)
		}
	})

	for _, args := range [][]string{{"nope"}, {"invite", "extra"}} {
		t.Run("rejects "+strings.Join(args, " "), func(t *testing.T) {
			err := app.Execute(ctx, args, envFrom(nil), io.Discard, discardLogger())
			if err == nil || !strings.Contains(err.Error(), "unknown command") {
				t.Errorf("Execute() = %v, want an unknown command error", err)
			}
		})
	}
}

// TestAccountLifecycle walks through the whole flow over HTTP: first invitation
// from the command line, registration, session, inviting someone else, logout, login.
func TestAccountLifecycle(t *testing.T) {
	url := testutil.StartPostgres(t)
	env := map[string]string{"DATABASE_URL": url, "COOKIE_SECURE": "false"}

	var out bytes.Buffer
	if err := app.Invite(context.Background(), envFrom(env), &out, discardLogger()); err != nil {
		t.Fatal(err)
	}
	firstCode := strings.TrimSpace(out.String())

	base, stop := startServer(t, env)
	defer stop()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	call := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var payload io.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			payload = bytes.NewReader(raw)
		}
		req, _ := http.NewRequest(method, base+path, payload)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var decoded map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&decoded)
		return resp.StatusCode, decoded
	}

	if status, _ := call(http.MethodGet, "/auth/me", nil); status != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me without session = %d, want 401", status)
	}
	if status, _ := call(http.MethodPost, "/invitations", nil); status != http.StatusUnauthorized {
		t.Fatalf("POST /invitations without session = %d, want 401", status)
	}

	status, user := call(http.MethodPost, "/auth/register", map[string]string{"username": "alice", "password": "a perfectly fine password", "invitationCode": firstCode})
	if status != http.StatusCreated || user["username"] != "alice" {
		t.Fatalf("register = %d %v", status, user)
	}
	if status, me := call(http.MethodGet, "/auth/me", nil); status != http.StatusOK || me["username"] != "alice" {
		t.Fatalf("GET /auth/me after registering = %d %v", status, me)
	}

	status, invitation := call(http.MethodPost, "/invitations", nil)
	secondCode, _ := invitation["code"].(string)
	if status != http.StatusCreated || secondCode == "" {
		t.Fatalf("POST /invitations = %d %v", status, invitation)
	}

	if status, _ := call(http.MethodPost, "/auth/logout", nil); status != http.StatusNoContent {
		t.Fatalf("logout = %d, want 204", status)
	}
	if status, _ := call(http.MethodGet, "/auth/me", nil); status != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me after logout = %d, want 401", status)
	}

	if status, _ := call(http.MethodPost, "/auth/login", map[string]string{"username": "alice", "password": "wrong password!!"}); status != http.StatusUnauthorized {
		t.Fatalf("login with a wrong password = %d, want 401", status)
	}
	if status, _ := call(http.MethodPost, "/auth/login", map[string]string{"username": "alice", "password": "a perfectly fine password"}); status != http.StatusOK {
		t.Fatalf("login = %d, want 200", status)
	}

	status, other := call(http.MethodPost, "/auth/register", map[string]string{"username": "bobby", "password": "another fine password", "invitationCode": secondCode})
	if status != http.StatusCreated || other["username"] != "bobby" {
		t.Fatalf("register with the second invitation = %d %v", status, other)
	}
	if status, _ := call(http.MethodPost, "/auth/register", map[string]string{"username": "carol", "password": "yet another password", "invitationCode": secondCode}); status != http.StatusForbidden {
		t.Fatalf("register with a used invitation = %d, want 403", status)
	}
}
