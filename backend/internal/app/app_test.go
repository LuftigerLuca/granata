package app_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/app"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/storage"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// mediaDir is the storage of all tests that do not set MEDIA_DIR themselves.
var mediaDir string

func TestMain(m *testing.M) {
	var err error
	if mediaDir, err = os.MkdirTemp("", "granata-media-"); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(mediaDir)
	os.Exit(code)
}

// envFrom adds what most tests do not care about. Nothing listens at the address of the bucket,
// which must not keep the backend from working.
func envFrom(env map[string]string) func(string) string {
	values := map[string]string{
		"MEDIA_DIR": mediaDir, "S3_ENDPOINT": "http://127.0.0.1:1", "S3_REGION": "us-east-1",
		"S3_BUCKET": "screenshots", "S3_ACCESS_KEY": "granata", "S3_SECRET_KEY": "secret",
	}
	maps.Copy(values, env)
	return func(key string) string { return values[key] }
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

func TestRunFailsWithoutStorage(t *testing.T) {
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "MEDIA_DIR": "/dev/null/media"})
	if err := app.Run(context.Background(), env, discardLogger()); err == nil {
		t.Error("Run() with an impossible MEDIA_DIR = nil, want error")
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

func TestMakeAdmin(t *testing.T) {
	ctx := context.Background()
	url := testutil.StartPostgres(t)
	env := envFrom(map[string]string{"DATABASE_URL": url})
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := auth.NewService(pool)
	var out bytes.Buffer

	// Also the first command on an empty database works.
	if err := app.Execute(ctx, []string{"admin", "alice"}, env, &out, discardLogger()); !errors.Is(err, auth.ErrNotFound) || out.Len() != 0 {
		t.Errorf("Execute(admin) of an unknown user = %v, output %q, want ErrNotFound", err, out.String())
	}
	invitation, err := svc.CreateInvitation(ctx, uuid.NullUUID{})
	if err != nil {
		t.Fatal(err)
	}
	_, session, err := svc.Register(ctx, "192.0.2.1", "alice", "a perfectly fine password", invitation.Code)
	if err != nil {
		t.Fatal(err)
	}

	if err := app.Execute(ctx, []string{"admin", "alice"}, env, &out, discardLogger()); err != nil || out.String() != "alice is an admin now.\n" {
		t.Errorf("Execute(admin) = %v, output %q", err, out.String())
	}
	if user, err := svc.Authenticate(ctx, session.Token); err != nil || !user.Admin {
		t.Errorf("Authenticate() = %+v, %v, want an admin", user, err)
	}
	if err := app.MakeAdmin(ctx, "alice", envFrom(nil), io.Discard); err == nil {
		t.Error("MakeAdmin() without DATABASE_URL = nil, want error")
	}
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

	for _, args := range [][]string{{"nope"}, {"invite", "extra"}, {"admin"}, {"admin", "alice", "extra"}} {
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

// TestLineupsBelongToTheirOwner walks through the lineup API with two users
// against the real server and database.
func TestLineupsBelongToTheirOwner(t *testing.T) {
	env := map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "COOKIE_SECURE": "false"}
	base, stop := startServer(t, env)
	defer stop()

	type user struct {
		call func(method, path string, body any) (int, []byte)
	}
	newUser := func(name string) user {
		var out bytes.Buffer
		if err := app.Invite(context.Background(), envFrom(env), &out, discardLogger()); err != nil {
			t.Fatal(err)
		}
		jar, _ := cookiejar.New(nil)
		client := &http.Client{Jar: jar}
		call := func(method, path string, body any) (int, []byte) {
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
			raw, _ := io.ReadAll(resp.Body)
			return resp.StatusCode, raw
		}
		status, raw := call(http.MethodPost, "/auth/register", map[string]string{
			"username": name, "password": "a perfectly fine password", "invitationCode": strings.TrimSpace(out.String()),
		})
		if status != http.StatusCreated {
			t.Fatalf("register %s = %d %s", name, status, raw)
		}
		return user{call: call}
	}
	alice, bobby := newUser("alice"), newUser("bobby")

	lineup := map[string]any{
		"map": "nuke", "throwLayer": "default", "targetLayer": "lower",
		"title": "Vent smoke", "description": "Jump throw.",
		"grenadeType": "smoke", "side": "t", "technique": "jump", "strength": "left_click",
		"throw": map[string]float64{"x": 1, "y": 2, "z": 3}, "target": map[string]float64{"x": 4, "y": 5, "z": -600},
		"pitch": -12.5, "yaw": 90, "tags": []string{"B-Site", "retake"},
	}
	decode := func(raw []byte) map[string]any {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return m
	}

	status, raw := alice.call(http.MethodPost, "/lineups", lineup)
	if status != http.StatusCreated {
		t.Fatalf("create = %d %s", status, raw)
	}
	created := decode(raw)
	id := created["id"].(string)
	if tags := created["tags"].([]any); len(tags) != 2 || tags[0] != "b-site" || tags[1] != "retake" {
		t.Errorf("tags = %v, want them normalized and sorted", tags)
	}

	if status, raw := alice.call(http.MethodGet, "/lineups/"+id, nil); status != http.StatusOK || decode(raw)["title"] != "Vent smoke" {
		t.Errorf("the owner reads it: %d %s", status, raw)
	}

	// Bobby can read it, but not change or delete it.
	if status, raw := bobby.call(http.MethodGet, "/lineups/"+id, nil); status != http.StatusOK || decode(raw)["owner"] != "alice" {
		t.Errorf("a foreign read = %d %s, want the lineup of alice", status, raw)
	}
	changed := map[string]any{}
	for k, v := range lineup {
		changed[k] = v
	}
	changed["title"] = "Stolen"
	if status, _ := bobby.call(http.MethodPut, "/lineups/"+id, changed); status != http.StatusNotFound {
		t.Errorf("a foreign update = %d, want 404", status)
	}
	if status, _ := bobby.call(http.MethodDelete, "/lineups/"+id, nil); status != http.StatusNotFound {
		t.Errorf("a foreign delete = %d, want 404", status)
	}
	if status, raw := bobby.call(http.MethodGet, "/lineups?mine=true", nil); status != http.StatusOK || strings.TrimSpace(string(raw)) != "{\"hasMore\":false,\"items\":[]}" {
		t.Errorf("Bobby's own lineups = %d %s, want an empty list", status, raw)
	}

	// The owner still has it, unchanged, and can change and delete it.
	if status, raw := alice.call(http.MethodGet, "/lineups", nil); status != http.StatusOK || !strings.Contains(string(raw), `"Vent smoke"`) {
		t.Errorf("the owner's list = %d %s", status, raw)
	}
	changed["title"] = "Vent smoke v2"
	if status, raw := alice.call(http.MethodPut, "/lineups/"+id, changed); status != http.StatusOK || decode(raw)["title"] != "Vent smoke v2" {
		t.Errorf("the owner updates it: %d %s", status, raw)
	}
	changed["map"] = "atlantis"
	if status, raw := alice.call(http.MethodPut, "/lineups/"+id, changed); status != http.StatusBadRequest || decode(raw)["code"] != "invalid_input" {
		t.Errorf("an invalid update = %d %s, want 400 invalid_input", status, raw)
	}
	if status, _ := alice.call(http.MethodDelete, "/lineups/"+id, nil); status != http.StatusNoContent {
		t.Errorf("the owner deletes it = %d, want 204", status)
	}
	if status, _ := alice.call(http.MethodGet, "/lineups/"+id, nil); status != http.StatusNotFound {
		t.Errorf("a read after deleting = %d, want 404", status)
	}
}

func TestMigrateMediaMovesTheScreenshotsToTheBucket(t *testing.T) {
	ctx := context.Background()
	url, bucket, dir := testutil.StartPostgres(t), testutil.StartS3(t), t.TempDir()
	env := envFrom(map[string]string{
		"DATABASE_URL": url, "MEDIA_DIR": dir, "S3_ENDPOINT": bucket.Endpoint,
		"S3_BUCKET": bucket.Bucket, "S3_SECRET_KEY": bucket.SecretKey,
	})
	run := func() (string, error) {
		var out bytes.Buffer
		err := app.Execute(ctx, []string{"migrate-media"}, env, &out, discardLogger())
		return out.String(), err
	}
	if out, err := run(); err != nil || out != "0 copied, 0 skipped, 0 missing\n" {
		t.Fatalf("without screenshots = %q, %v", out, err)
	}

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	for _, stmt := range []string{
		`INSERT INTO users (id, username, password_hash) VALUES ('00000000-0000-0000-0000-0000000000a1', 'alice', 'hash')`,
		`INSERT INTO lineups (id, owner_id, map_id, title, grenade_type, side, technique, strength,
		   throw_layer_id, throw_x, throw_y, target_layer_id, target_x, target_y, pitch, yaw)
		 SELECT '00000000-0000-0000-0000-0000000000b1', '00000000-0000-0000-0000-0000000000a1', m.id, 'Smoke',
		   'smoke', 't', 'standing', 'left_click', l.id, 0, 0, l.id, 0, 0, 0, 0
		 FROM maps m JOIN map_layers l ON l.map_id = m.id WHERE m.slug = 'mirage' LIMIT 1`,
		`INSERT INTO lineup_media (lineup_id, kind, storage_path, position)
		 VALUES ('00000000-0000-0000-0000-0000000000b1', 'image', 'a.webp', 1), ('00000000-0000-0000-0000-0000000000b1', 'image', 'b.webp', 2)`,
	} {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "a.webp"), []byte("picture"), 0o600); err != nil {
		t.Fatal(err)
	}

	if out, err := run(); err == nil || out != "missing: b.webp\n1 copied, 0 skipped, 1 missing\n" {
		t.Errorf("with a missing file = %q, %v, want an error", out, err)
	}
	if data, err := storage.NewBucket(bucket).Read(ctx, "a.webp"); err != nil || string(data) != "picture" {
		t.Errorf("in the bucket = %q, %v", data, err)
	}
	if data, err := fs.ReadFile(os.DirFS(dir), "a.webp"); err != nil || string(data) != "picture" {
		t.Errorf("the original = %q, %v, want it unchanged", data, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.webp"), []byte("another"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(); err != nil || out != "1 copied, 1 skipped, 0 missing\n" {
		t.Errorf("again = %q, %v", out, err)
	}
}

func TestMigrateMediaFailures(t *testing.T) {
	url := testutil.StartPostgres(t)
	for name, env := range map[string]map[string]string{
		"no database":  {},
		"no directory": {"DATABASE_URL": url, "MEDIA_DIR": "/dev/null/media"},
	} {
		if err := app.MigrateMedia(context.Background(), envFrom(env), io.Discard); err == nil {
			t.Errorf("%s: MigrateMedia() = nil, want an error", name)
		}
	}
}

func TestRunFailsWithoutDemoStorage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demos"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	env := envFrom(map[string]string{"DATABASE_URL": testutil.StartPostgres(t), "MEDIA_DIR": dir})
	if err := app.Run(context.Background(), env, discardLogger()); err == nil {
		t.Error("Run() with a file in place of the demo directory = nil, want error")
	}
}

// TestDemosAreProcessedAfterARestart starts the server with a demo that a stopped server
// left behind in the middle of its processing.
func TestDemosAreProcessedAfterARestart(t *testing.T) {
	ctx := context.Background()
	url := testutil.StartPostgres(t)
	env := map[string]string{"DATABASE_URL": url, "MEDIA_DIR": t.TempDir()}
	_, stop := startServer(t, env) // migrates and creates the directory
	stop()

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	const id = "00000000-0000-0000-0000-0000000000d1"
	for _, stmt := range []string{
		`INSERT INTO users (id, username, password_hash) VALUES ('00000000-0000-0000-0000-0000000000a1', 'alice', 'hash')`,
		`INSERT INTO demo_imports (id, owner_id, file_name, size, received, status, attempts)
		 VALUES ('` + id + `', '00000000-0000-0000-0000-0000000000a1', 'a.dem', 100, 100, 'running', 1)`,
	} {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(env["MEDIA_DIR"], "demos", id)
	packed, err := os.Open("../../../testdata/demos/inferno.dem.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = packed.Close() }()
	demo, err := gzip.NewReader(packed)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(demo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}

	_, stop = startServer(t, env)
	defer stop()
	var status string
	for deadline := time.Now().Add(10 * time.Second); status != "done" && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if err := conn.QueryRow(ctx, `SELECT status FROM demo_imports`).Scan(&status); err != nil {
			t.Fatal(err)
		}
	}
	var throws int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM demo_throws`).Scan(&throws); err != nil || status != "done" || throws != 3 {
		t.Errorf("status = %s with %d throws, %v, want done with 3", status, throws, err)
	}
}
