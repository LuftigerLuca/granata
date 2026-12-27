package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// idle moves the last activity of a user into the past, as if there had been no request since then.
func idle(t *testing.T, pool *pgxpool.Pool, username, interval string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `UPDATE users SET last_active_at = now() - $2::interval WHERE username = $1`, username, interval); err != nil {
		t.Fatal(err)
	}
}

// visit returns when a user was last active and since when something is new for them.
func visit(t *testing.T, pool *pgxpool.Pool, username string) (active, since time.Time) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), `SELECT last_active_at, news_since FROM users WHERE username = $1`, username).Scan(&active, &since); err != nil {
		t.Fatal(err)
	}
	return active, since
}

func TestVisits(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	_, session := register(t, svc, "alice")
	register(t, svc, "bobby")
	bobbyActive, bobbySince := visit(t, pool, "bobby")
	authenticate := func(t *testing.T) {
		t.Helper()
		if _, err := svc.Authenticate(ctx, session.Token); err != nil {
			t.Fatal(err)
		}
	}

	registered, since := visit(t, pool, "alice")
	if !registered.Equal(since) || time.Since(since) > time.Minute {
		t.Errorf("a new account was active at %v and has news since %v, want both now", registered, since)
	}

	t.Run("a request right after another one writes nothing", func(t *testing.T) {
		authenticate(t)
		if active, got := visit(t, pool, "alice"); !active.Equal(registered) || !got.Equal(since) {
			t.Errorf("visit = %v, %v, want no change", active, got)
		}
	})

	t.Run("activity continues the visit", func(t *testing.T) {
		idle(t, pool, "alice", "3 hours 59 minutes")
		authenticate(t)
		if active, got := visit(t, pool, "alice"); time.Since(active) > time.Minute || !got.Equal(since) {
			t.Errorf("visit = %v, %v, want activity now and news since %v", active, got, since)
		}
	})

	t.Run("checking the session is no activity", func(t *testing.T) {
		idle(t, pool, "alice", "5 hours")
		ended, _ := visit(t, pool, "alice")
		if user, err := svc.CheckSession(ctx, session.Token); err != nil || user.Username != "alice" {
			t.Fatalf("CheckSession() = %+v, %v, want alice", user, err)
		}
		if _, err := svc.CheckSession(ctx, "unknown"); !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("CheckSession() = %v, want ErrUnauthenticated", err)
		}
		if active, got := visit(t, pool, "alice"); !active.Equal(ended) || !got.Equal(since) {
			t.Errorf("visit = %v, %v, want no change", active, got)
		}
	})

	t.Run("parallel requests after 4 hours start one visit", func(t *testing.T) {
		idle(t, pool, "alice", "4 hours 1 minute")
		ended, _ := visit(t, pool, "alice")
		// What was still being written at the end of the visit is new, too.
		want := ended.Add(-30 * time.Second)
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				if _, err := svc.Authenticate(ctx, session.Token); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if active, got := visit(t, pool, "alice"); time.Since(active) > time.Minute || !got.Equal(want) {
			t.Errorf("visit = %v, %v, want activity now and news since %v", active, got, want)
		}
	})

	if active, got := visit(t, pool, "bobby"); !active.Equal(bobbyActive) || !got.Equal(bobbySince) {
		t.Errorf("the visit of another user changed to %v, %v", active, got)
	}
}
