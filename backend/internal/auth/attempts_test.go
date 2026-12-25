package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

const (
	testClient  = "192.0.2.1"
	otherClient = "192.0.2.2"
	badPassword = "the wrong password"
)

// clock makes the time of a service a variable.
func clock(svc *Service) *time.Time {
	now := time.Now()
	svc.now = func() time.Time { return now }
	return &now
}

func login(svc *Service, client, username, password string) error {
	_, _, err := svc.Login(context.Background(), client, username, password)
	return err
}

func failLogins(t *testing.T, svc *Service, client, username string, times int) {
	t.Helper()
	for i := range times {
		if err := login(svc, client, username, badPassword); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("failed login %d = %v, want ErrInvalidCredentials", i+1, err)
		}
	}
}

func wantBlocked(t *testing.T, err error, wait time.Duration) {
	t.Helper()
	var blocked *TooManyAttemptsError
	if !errors.As(err, &blocked) {
		t.Fatalf("err = %v, want a TooManyAttemptsError", err)
	}
	if diff := blocked.RetryAfter - wait; diff.Abs() > time.Second {
		t.Errorf("retry after %v, want %v", blocked.RetryAfter, wait)
	}
}

func TestFailedLoginsBlockAUserForOneClient(t *testing.T) {
	svc, _ := newService(t)
	register(t, svc, "alice")
	register(t, svc, "bobby")
	now := clock(svc)

	failLogins(t, svc, testClient, "alice", maxUserFailures-1)
	*now = now.Add(10 * time.Minute)
	failLogins(t, svc, testClient, " ALICE ", 1)

	// The block lasts from the last failure, and trying on does not extend it.
	wantBlocked(t, login(svc, testClient, "alice", goodPassword), AttemptWindow)
	*now = now.Add(5 * time.Minute)
	wantBlocked(t, login(svc, testClient, "alice", goodPassword), AttemptWindow-5*time.Minute)

	// Others are not affected: neither Alice somewhere else nor Bobby here.
	if err := errors.Join(login(svc, otherClient, "alice", goodPassword), login(svc, testClient, "bobby", goodPassword)); err != nil {
		t.Errorf("logins of others = %v", err)
	}
	wantBlocked(t, login(svc, testClient, "alice", goodPassword), AttemptWindow-5*time.Minute)

	*now = now.Add(AttemptWindow - 5*time.Minute)
	if err := login(svc, testClient, "alice", goodPassword); err != nil {
		t.Errorf("login after the block = %v", err)
	}
}

func TestUnknownUsersAreBlockedLikeKnownOnes(t *testing.T) {
	svc, _ := newService(t)
	clock(svc)

	failLogins(t, svc, testClient, "nobody", maxUserFailures)

	wantBlocked(t, login(svc, testClient, "nobody", badPassword), AttemptWindow)
}

func TestASuccessfulLoginResetsTheUser(t *testing.T) {
	svc, _ := newService(t)
	register(t, svc, "alice")

	for range 2 {
		failLogins(t, svc, testClient, "alice", maxUserFailures-1)
		if err := login(svc, testClient, "alice", goodPassword); err != nil {
			t.Fatalf("the last allowed login = %v", err)
		}
	}
}

func TestOldFailuresAreForgottenAndRemoved(t *testing.T) {
	svc, pool := newService(t)
	now := clock(svc)

	failLogins(t, svc, testClient, "alice", maxUserFailures-1)
	*now = now.Add(AttemptWindow)
	failLogins(t, svc, testClient, "alice", maxUserFailures)
	wantBlocked(t, login(svc, testClient, "alice", badPassword), AttemptWindow)

	*now = now.Add(AttemptWindow)
	failLogins(t, svc, otherClient, "alice", 1)
	var rows int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM auth_attempts`).Scan(&rows); err != nil || rows != 2 {
		t.Errorf("%d rows are left, %v, want the 2 of the last login", rows, err)
	}
}

// failClient uses up the failures of a client, without the time for the passwords.
func failClient(t *testing.T, svc *Service, client string, times int) {
	t.Helper()
	for range times {
		if err := svc.countAttempt(context.Background(), loginClientKey(client), maxClientFailures); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFailedLoginsWithManyUsersBlockTheClient(t *testing.T) {
	svc, _ := newService(t)
	register(t, svc, "alice")
	clock(svc)

	failClient(t, svc, testClient, maxClientFailures-2)
	failLogins(t, svc, testClient, "user_1", 1)
	// A login with an own account neither counts nor resets the failures.
	for range 3 {
		if err := login(svc, testClient, "alice", goodPassword); err != nil {
			t.Fatalf("login before the limit = %v", err)
		}
	}
	failLogins(t, svc, testClient, "user_2", 1)

	wantBlocked(t, login(svc, testClient, "alice", goodPassword), AttemptWindow)
	if err := login(svc, otherClient, "alice", goodPassword); err != nil {
		t.Errorf("login from another client = %v", err)
	}
}

func TestParallelLoginsCannotPassTheLimit(t *testing.T) {
	svc, _ := newService(t)
	var tried atomic.Int32
	var wg sync.WaitGroup
	for range 4 * maxUserFailures {
		wg.Go(func() {
			if errors.Is(login(svc, testClient, "alice", badPassword), ErrInvalidCredentials) {
				tried.Add(1)
			}
		})
	}
	wg.Wait()
	if tried.Load() != maxUserFailures {
		t.Errorf("%d passwords were checked, want %d", tried.Load(), maxUserFailures)
	}
}

func TestWrongInvitationCodesBlockTheClient(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()
	codes := make([]string, 4)
	for i := range codes {
		codes[i] = invite(t, svc)
	}
	now := clock(svc)
	try := func(client, username, code string) error {
		_, _, err := svc.Register(ctx, client, username, goodPassword, code)
		return err
	}
	for range maxInvitationFailures - 2 {
		if err := svc.countAttempt(ctx, registrationKey(testClient), maxInvitationFailures); err != nil {
			t.Fatal(err)
		}
	}
	if err := try(testClient, "mallory", "guess"); !errors.Is(err, ErrInvalidInvitation) {
		t.Fatalf("a wrong code = %v, want ErrInvalidInvitation", err)
	}

	// None of these is a wrong code, so none of them counts.
	for i := range 2 {
		if err := try(testClient, fmt.Sprintf("user_%d", i), codes[i]); err != nil {
			t.Fatalf("registration %d = %v", i, err)
		}
		if err := try(testClient, "user_0", codes[2]); !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("a taken username = %v, want ErrUsernameTaken", err)
		}
		if err := try(testClient, "x", codes[2]); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("an invalid username = %v, want ErrInvalidInput", err)
		}
	}
	if err := try(testClient, "mallory", "guess"); !errors.Is(err, ErrInvalidInvitation) {
		t.Fatalf("the last allowed wrong code = %v, want ErrInvalidInvitation", err)
	}

	wantBlocked(t, try(testClient, "carol", codes[2]), AttemptWindow)
	if err := try(otherClient, "carol", codes[2]); err != nil {
		t.Errorf("registration from another client = %v", err)
	}
	if err := login(svc, testClient, "carol", goodPassword); err != nil {
		t.Errorf("login of the blocked client = %v, want it to work", err)
	}
	*now = now.Add(AttemptWindow)
	if err := try(testClient, "dave", codes[3]); err != nil {
		t.Errorf("registration after the block = %v", err)
	}
}

func TestDatabaseFailuresOfFailedAttemptsAreReported(t *testing.T) {
	svc, pool := newService(t)
	register(t, svc, "alice")
	expected := func(err, want error) error {
		if errors.Is(err, want) {
			return nil
		}
		return err
	}

	for i, username := range []string{"alice", "nobody"} {
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			return expected(login(NewService(db), fmt.Sprintf("192.0.2.%d", i), username, badPassword), ErrInvalidCredentials)
		})
	}
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, _, err := NewService(db).Register(context.Background(), testClient, "bobby", goodPassword, "guess")
		return expected(err, ErrInvalidInvitation)
	})
}

// All visitors behind an address share the counter of the client, so what succeeds must
// not wait for it.
func TestASuccessDoesNotWaitForTheCounterOfTheClient(t *testing.T) {
	svc, pool := newService(t)
	code, other := invite(t, svc), invite(t, svc)
	failLogins(t, svc, testClient, "nobody", 1)
	if _, _, err := svc.Register(context.Background(), testClient, "bobby", goodPassword, "guess"); !errors.Is(err, ErrInvalidInvitation) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM auth_attempts WHERE key = ANY($1) FOR UPDATE`, []string{loginClientKey(testClient), registrationKey(testClient)}); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Register(ctx, testClient, "alice", goodPassword, code); err != nil {
		t.Errorf("Register() = %v", err)
	}
	if _, _, err := svc.Register(ctx, testClient, "alice", goodPassword, other); !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("Register() with a taken username = %v", err)
	}
	if _, _, err := svc.Login(ctx, testClient, "alice", goodPassword); err != nil {
		t.Errorf("Login() = %v", err)
	}
}

func TestTooManyAttemptsError(t *testing.T) {
	for wait, want := range map[time.Duration]int{0: 1, time.Millisecond: 1, 1500 * time.Millisecond: 2, time.Minute: 60} {
		if got := (&TooManyAttemptsError{RetryAfter: wait}).Seconds(); got != want {
			t.Errorf("Seconds() of %v = %d, want %d", wait, got, want)
		}
	}
	if got := (&TooManyAttemptsError{RetryAfter: time.Minute}).Error(); got != "too many attempts, retry after 1m0s" {
		t.Errorf("Error() = %q", got)
	}
}
