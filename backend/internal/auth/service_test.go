package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

const goodPassword = "a perfectly fine password"

func newPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func newService(t *testing.T) (*Service, *pgxpool.Pool) {
	t.Helper()
	pool := newPool(t)
	return NewService(pool), pool
}

func invite(t *testing.T, svc *Service) string {
	t.Helper()
	inv, err := svc.CreateInvitation(context.Background(), uuid.NullUUID{})
	if err != nil {
		t.Fatal(err)
	}
	return inv.Code
}

func register(t *testing.T, svc *Service, username string) (User, Session) {
	t.Helper()
	user, session, err := svc.Register(context.Background(), username, goodPassword, invite(t, svc))
	if err != nil {
		t.Fatalf("Register(%q) = %v", username, err)
	}
	return user, session
}

func TestRegister(t *testing.T) {
	ctx := context.Background()

	t.Run("creates the user and a working session", func(t *testing.T) {
		svc, _ := newService(t)
		user, session, err := svc.Register(ctx, "alice", goodPassword, invite(t, svc))
		if err != nil {
			t.Fatal(err)
		}
		if user.Username != "alice" || user.ID == uuid.Nil {
			t.Errorf("user = %+v", user)
		}
		if !session.ExpiresAt.After(time.Now().Add(SessionTTL - time.Minute)) {
			t.Errorf("session expires at %v, want about %v from now", session.ExpiresAt, SessionTTL)
		}
		got, err := svc.Authenticate(ctx, session.Token)
		if err != nil || got != user {
			t.Errorf("Authenticate() = (%+v, %v), want (%+v, nil)", got, err, user)
		}
	})

	t.Run("normalizes the username", func(t *testing.T) {
		svc, _ := newService(t)
		user, _, err := svc.Register(ctx, "  Alice ", goodPassword, invite(t, svc))
		if err != nil || user.Username != "alice" {
			t.Errorf("Register() = (%+v, %v), want username alice", user, err)
		}
	})

	t.Run("an invitation works only once", func(t *testing.T) {
		svc, _ := newService(t)
		code := invite(t, svc)
		if _, _, err := svc.Register(ctx, "alice", goodPassword, code); err != nil {
			t.Fatal(err)
		}
		if _, _, err := svc.Register(ctx, "bobby", goodPassword, code); !errors.Is(err, ErrInvalidInvitation) {
			t.Errorf("second Register() = %v, want ErrInvalidInvitation", err)
		}
	})

	t.Run("rejects unknown codes", func(t *testing.T) {
		svc, _ := newService(t)
		if _, _, err := svc.Register(ctx, "alice", goodPassword, "nope"); !errors.Is(err, ErrInvalidInvitation) {
			t.Errorf("Register() = %v, want ErrInvalidInvitation", err)
		}
	})

	t.Run("rejects expired invitations", func(t *testing.T) {
		svc, _ := newService(t)
		svc.now = func() time.Time { return time.Now().Add(-2 * InvitationTTL) }
		code := invite(t, svc)
		svc.now = time.Now
		if _, _, err := svc.Register(ctx, "alice", goodPassword, code); !errors.Is(err, ErrInvalidInvitation) {
			t.Errorf("Register() = %v, want ErrInvalidInvitation", err)
		}
	})

	t.Run("a taken username keeps the invitation usable", func(t *testing.T) {
		svc, _ := newService(t)
		register(t, svc, "alice")
		code := invite(t, svc)
		if _, _, err := svc.Register(ctx, "alice", goodPassword, code); !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("Register() = %v, want ErrUsernameTaken", err)
		}
		if _, _, err := svc.Register(ctx, "bobby", goodPassword, code); err != nil {
			t.Errorf("Register() with the same invitation and a free name = %v, want nil", err)
		}
	})

	invalid := []struct {
		name, username, password string
	}{
		{"username too short", "ab", goodPassword},
		{"username too long", strings.Repeat("a", 33), goodPassword},
		{"username with a space", "al ice", goodPassword},
		{"username with a dash", "al-ice", goodPassword},
		{"password too short", "alice", "short"},
		{"password too long", "alice", strings.Repeat("p", 129)},
	}
	for _, tt := range invalid {
		t.Run("rejects: "+tt.name, func(t *testing.T) {
			svc, _ := newService(t)
			_, _, err := svc.Register(ctx, tt.username, tt.password, invite(t, svc))
			if !errors.Is(err, ErrInvalidInput) {
				t.Errorf("Register() = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	user, _ := register(t, svc, "alice")

	t.Run("starts a session", func(t *testing.T) {
		got, session, err := svc.Login(ctx, "alice", goodPassword)
		if err != nil || got != user {
			t.Fatalf("Login() = (%+v, _, %v), want %+v", got, err, user)
		}
		if who, err := svc.Authenticate(ctx, session.Token); err != nil || who != user {
			t.Errorf("Authenticate() = (%+v, %v)", who, err)
		}
	})

	t.Run("ignores case and whitespace of the username", func(t *testing.T) {
		if _, _, err := svc.Login(ctx, " ALICE ", goodPassword); err != nil {
			t.Errorf("Login() = %v, want nil", err)
		}
	})

	t.Run("rejects a wrong password", func(t *testing.T) {
		if _, _, err := svc.Login(ctx, "alice", "the wrong password"); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login() = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("rejects an unknown user the same way", func(t *testing.T) {
		if _, _, err := svc.Login(ctx, "nobody", goodPassword); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login() = %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("reports a corrupt stored hash as an internal error", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `INSERT INTO users (username, password_hash) VALUES ('broken', 'not-a-hash')`); err != nil {
			t.Fatal(err)
		}
		_, _, err := svc.Login(ctx, "broken", goodPassword)
		if err == nil || errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login() = %v, want an internal error", err)
		}
	})
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	user, session := register(t, svc, "alice")

	if got, err := svc.Authenticate(ctx, session.Token); err != nil || got != user {
		t.Errorf("valid token: Authenticate() = (%+v, %v)", got, err)
	}
	for name, token := range map[string]string{"empty": "", "unknown": "unknown-token"} {
		if _, err := svc.Authenticate(ctx, token); !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("%s token: Authenticate() = %v, want ErrUnauthenticated", name, err)
		}
	}

	t.Run("expired sessions do not authenticate", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, created_at, expires_at)
			VALUES ($1, $2, now() - interval '2 days', now() - interval '1 day')`, hashToken("old-token"), user.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Authenticate(ctx, "old-token"); !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("Authenticate() = %v, want ErrUnauthenticated", err)
		}
	})
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	_, session := register(t, svc, "alice")

	if err := svc.Logout(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, session.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("Authenticate() after logout = %v, want ErrUnauthenticated", err)
	}
	for name, token := range map[string]string{"empty": "", "unknown": "unknown-token", "again": session.Token} {
		if err := svc.Logout(ctx, token); err != nil {
			t.Errorf("%s token: Logout() = %v, want nil", name, err)
		}
	}
}

func TestCreateInvitation(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	user, _ := register(t, svc, "alice")

	inv, err := svc.CreateInvitation(ctx, uuid.NullUUID{UUID: user.ID, Valid: true})
	if err != nil {
		t.Fatal(err)
	}
	if !inv.ExpiresAt.After(time.Now().Add(InvitationTTL - time.Minute)) {
		t.Errorf("invitation expires at %v", inv.ExpiresAt)
	}

	var storedHash string
	var createdBy uuid.NullUUID
	err = pool.QueryRow(ctx, `SELECT code_hash, created_by FROM invitations WHERE code_hash = $1`, hashToken(inv.Code)).Scan(&storedHash, &createdBy)
	if err != nil {
		t.Fatal(err)
	}
	if storedHash == inv.Code {
		t.Error("the invitation code is stored in plain text")
	}
	if createdBy.UUID != user.ID {
		t.Errorf("created_by = %v, want %v", createdBy, user.ID)
	}
}

// --- failure paths -----------------------------------------------------------

var errInjected = errors.New("injected failure")

// faultDB fails the failAt-th database operation (statements, Begin, Commit).
type faultDB struct {
	DB
	failAt int
	calls  int
}

func (f *faultDB) fail() bool {
	f.calls++
	return f.calls == f.failAt
}

func (f *faultDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if f.fail() {
		return pgconn.CommandTag{}, errInjected
	}
	return f.DB.Exec(ctx, sql, args...)
}

func (f *faultDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if f.fail() {
		return nil, errInjected
	}
	return f.DB.Query(ctx, sql, args...)
}

func (f *faultDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if f.fail() {
		return errRow{}
	}
	return f.DB.QueryRow(ctx, sql, args...)
}

func (f *faultDB) Begin(ctx context.Context) (pgx.Tx, error) {
	if f.fail() {
		return nil, errInjected
	}
	tx, err := f.DB.Begin(ctx)
	return &faultTx{Tx: tx, db: f}, err
}

type errRow struct{}

func (errRow) Scan(...any) error { return errInjected }

type faultTx struct {
	pgx.Tx
	db *faultDB
}

func (t *faultTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if t.db.fail() {
		return pgconn.CommandTag{}, errInjected
	}
	return t.Tx.Exec(ctx, sql, args...)
}

func (t *faultTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if t.db.fail() {
		return nil, errInjected
	}
	return t.Tx.Query(ctx, sql, args...)
}

func (t *faultTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if t.db.fail() {
		return errRow{}
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

func (t *faultTx) Commit(ctx context.Context) error {
	if t.db.fail() {
		return errInjected
	}
	return t.Tx.Commit(ctx)
}

// failingReader fails its failAt-th read, to simulate missing entropy.
type failingReader struct {
	failAt, reads int
}

func (r *failingReader) Read(p []byte) (int, error) {
	r.reads++
	if r.reads == r.failAt {
		return 0, errInjected
	}
	return randReaderOriginal.Read(p)
}

var randReaderOriginal = randReader

// sweep runs op with a fault injected at every database operation in turn and
// requires that each injected fault surfaces as an error. It ends with the first
// run in which no fault was triggered, which must succeed.
func sweep(t *testing.T, pool *pgxpool.Pool, op func(*Service) error) {
	t.Helper()
	for n := 1; n < 100; n++ {
		f := &faultDB{DB: pool, failAt: n}
		err := op(NewService(f))
		if f.calls < n {
			if err != nil {
				t.Fatalf("without an injected fault the operation failed: %v", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("a failure of database operation %d was swallowed", n)
		}
	}
	t.Fatal("the operation never completed")
}

// sweepEntropy does the same for failing random number reads.
func sweepEntropy(t *testing.T, svc *Service, op func(*Service) error) {
	t.Helper()
	t.Cleanup(func() { randReader = randReaderOriginal })
	for n := 1; n < 100; n++ {
		r := &failingReader{failAt: n}
		randReader = r
		err := op(svc)
		randReader = randReaderOriginal
		if r.reads < n {
			if err != nil {
				t.Fatalf("without an injected fault the operation failed: %v", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("a failure of random read %d was swallowed", n)
		}
	}
	t.Fatal("the operation never completed")
}

func TestDatabaseFailuresAreReported(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	_, session := register(t, svc, "alice")

	t.Run("register", func(t *testing.T) {
		code := invite(t, svc)
		sweep(t, pool, func(s *Service) error {
			_, _, err := s.Register(ctx, "bobby", goodPassword, code)
			return err
		})
	})
	t.Run("login", func(t *testing.T) {
		sweep(t, pool, func(s *Service) error {
			_, _, err := s.Login(ctx, "alice", goodPassword)
			return err
		})
	})
	t.Run("authenticate", func(t *testing.T) {
		sweep(t, pool, func(s *Service) error {
			_, err := s.Authenticate(ctx, session.Token)
			return err
		})
	})
	t.Run("logout", func(t *testing.T) {
		sweep(t, pool, func(s *Service) error { return s.Logout(ctx, "any-token") })
	})
	t.Run("create invitation", func(t *testing.T) {
		sweep(t, pool, func(s *Service) error {
			_, err := s.CreateInvitation(ctx, uuid.NullUUID{})
			return err
		})
	})
}

func TestMissingEntropyIsReported(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)

	t.Run("register", func(t *testing.T) {
		code := invite(t, svc)
		sweepEntropy(t, svc, func(s *Service) error {
			_, _, err := s.Register(ctx, "bobby", goodPassword, code)
			return err
		})
	})
	t.Run("login", func(t *testing.T) {
		register(t, svc, "alice")
		sweepEntropy(t, svc, func(s *Service) error {
			_, _, err := s.Login(ctx, "alice", goodPassword)
			return err
		})
	})
	t.Run("create invitation", func(t *testing.T) {
		sweepEntropy(t, svc, func(s *Service) error {
			_, err := s.CreateInvitation(ctx, uuid.NullUUID{})
			return err
		})
	})
}

func TestDummyHashUsesTheCurrentParameters(t *testing.T) {
	real, err := HashPassword("anything")
	if err != nil {
		t.Fatal(err)
	}
	prefix := func(h string) string { return h[:strings.LastIndex(h[:strings.LastIndex(h, "$")], "$")] }
	if prefix(dummyHash) != prefix(real) {
		t.Errorf("dummy hash parameters %q differ from the current ones %q", prefix(dummyHash), prefix(real))
	}
	if ok, err := VerifyPassword("anything", dummyHash); ok || err != nil {
		t.Errorf("VerifyPassword() on the dummy hash = (%v, %v), want (false, nil)", ok, err)
	}
}
