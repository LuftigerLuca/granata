package live_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/live"
)

var (
	strat = uuid.New()
	phase = uuid.New()
	owner = live.User{ID: uuid.New(), Name: "olga", Owner: true}
	guest = live.User{ID: uuid.New(), Name: "gus"}
	line  = []live.Point{{X: 1, Y: 2, Layer: "default"}, {X: 3, Y: 4, Layer: "default"}}
)

func next(t *testing.T, s *live.Stream) live.State {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	state, err := s.Next(ctx)
	if err != nil {
		t.Fatalf("Next() = %v", err)
	}
	return state
}

func wantEnd(t *testing.T, s *live.Stream) {
	t.Helper()
	if _, err := s.Next(t.Context()); !errors.Is(err, live.ErrNotLive) {
		t.Fatalf("Next() = %v, want ErrNotLive", err)
	}
}

func TestSession(t *testing.T) {
	h := live.NewHub()
	if h.Active(strat) {
		t.Fatal("the strat is live before anybody presents it")
	}
	h.Present(strat, 3, phase, false)
	if !h.Active(strat) {
		t.Fatal("the strat is not live")
	}

	watching := h.Watch(strat, owner)
	defer watching.Close()
	state := next(t, watching)
	if state.Version != 3 || state.Phase != phase || state.GuestsDraw || len(state.Viewers) != 0 || len(state.Sketches) != 0 {
		t.Fatalf("first state = %+v", state)
	}

	tabs := []*live.Stream{h.Watch(strat, guest), h.Watch(strat, guest), h.Watch(strat, live.User{ID: uuid.New(), Name: "anna"})}
	if got := next(t, watching).Viewers; !slices.Equal(got, []string{"anna", "gus"}) {
		t.Fatalf("viewers = %v", got)
	}
	for _, tab := range tabs {
		tab.Close()
	}
	if got := next(t, watching).Viewers; len(got) != 0 {
		t.Fatalf("viewers after leaving = %v", got)
	}

	other := uuid.New()
	h.Present(strat, 2, other, true) // an older version than the one that is known
	if state = next(t, watching); state.Version != 3 || state.Phase != other || !state.GuestsDraw {
		t.Fatalf("state after a change = %+v", state)
	}
	h.Changed(strat, 5)
	if state = next(t, watching); state.Version != 5 {
		t.Fatalf("version = %d, want 5", state.Version)
	}
	h.Changed(uuid.New(), 5) // not live

	h.End(strat)
	h.End(strat)
	wantEnd(t, watching)
	if h.Active(strat) {
		t.Fatal("the strat is still live")
	}
}

func TestNextWaits(t *testing.T) {
	h := live.NewHub()
	h.Present(strat, 1, phase, false)
	s := h.Watch(strat, guest)
	defer s.Close()
	next(t, s)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Next(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Next() = %v, want context.Canceled", err)
	}
}

func TestWatchWithoutSession(t *testing.T) {
	s := live.NewHub().Watch(strat, owner)
	wantEnd(t, s)
	s.Close()
}

func TestClose(t *testing.T) {
	h := live.NewHub()
	h.Present(strat, 1, phase, false)
	s := h.Watch(strat, guest)
	h.Close()
	wantEnd(t, s)
}

func TestSketches(t *testing.T) {
	h := live.NewHub()
	if err := h.Draw(strat, owner, phase, line); !errors.Is(err, live.ErrNotLive) {
		t.Fatalf("Draw() without a session = %v", err)
	}
	if err := h.Clear(strat, owner); !errors.Is(err, live.ErrNotLive) {
		t.Fatalf("Clear() without a session = %v", err)
	}
	h.Present(strat, 1, phase, false)
	s := h.Watch(strat, owner)
	defer s.Close()
	draw := func(user live.User) {
		t.Helper()
		if err := h.Draw(strat, user, phase, line); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(user live.User) []live.Sketch {
		t.Helper()
		if err := h.Clear(strat, user); err != nil {
			t.Fatal(err)
		}
		return next(t, s).Sketches
	}

	if err := h.Draw(strat, guest, phase, line); !errors.Is(err, live.ErrForbidden) {
		t.Fatalf("Draw() of a guest = %v", err)
	}
	draw(owner)
	h.Present(strat, 1, phase, true)
	draw(guest)
	before := next(t, s).Sketches
	if len(before) != 2 || before[1].Author != guest || before[1].Phase != phase || !slices.Equal(before[1].Points, line) {
		t.Fatalf("sketches = %+v", before)
	}

	if left := clear(guest); len(left) != 1 || left[0].Author != owner {
		t.Fatalf("a guest left %+v", left)
	}
	if len(before) != 2 || before[1].Author != guest {
		t.Fatal("an earlier state changed")
	}
	draw(guest)
	if left := clear(owner); len(left) != 0 {
		t.Fatalf("the owner left %+v", left)
	}

	for range 105 {
		draw(owner)
	}
	if got := len(next(t, s).Sketches); got != 100 {
		t.Fatalf("%d sketches, want 100", got)
	}
}

func TestInvalidSketches(t *testing.T) {
	h := live.NewHub()
	h.Present(strat, 1, phase, false)
	for name, points := range map[string][]live.Point{
		"one point":    line[:1],
		"many points":  make([]live.Point, 101),
		"far x":        {{X: 100_001}, {}},
		"far y":        {{}, {Y: -100_001}},
		"a long layer": {{}, {Layer: strings.Repeat("x", 65)}},
	} {
		if err := h.Draw(strat, owner, phase, points); !errors.Is(err, live.ErrInvalidInput) {
			t.Errorf("%s: Draw() = %v, want ErrInvalidInput", name, err)
		}
	}
}

func TestSessionEndsWithoutItsOwner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := live.NewHub()
		wait := func(d time.Duration) {
			time.Sleep(d)
			synctest.Wait()
		}
		wantActive := func(want bool) {
			t.Helper()
			if got := h.Active(strat); got != want {
				t.Fatalf("Active() = %v, want %v", got, want)
			}
		}

		// Nobody ever watches.
		h.Present(strat, 1, phase, false)
		wait(9 * time.Minute)
		wantActive(true)
		wait(time.Minute)
		wantActive(false)

		// The owner stays, and comes back in time.
		h.Present(strat, 1, phase, false)
		first, second := h.Watch(strat, owner), h.Watch(strat, owner)
		first.Close()
		wait(time.Hour)
		wantActive(true)
		second.Close()
		wait(9 * time.Minute)
		third := h.Watch(strat, owner)
		wait(time.Hour)
		wantActive(true)

		// A guest does not keep it alive.
		s := h.Watch(strat, guest)
		third.Close()
		wait(10 * time.Minute)
		wantActive(false)
		next := func() error { _, err := s.Next(t.Context()); return err }
		if err := next(); !errors.Is(err, live.ErrNotLive) {
			t.Fatalf("Next() = %v, want ErrNotLive", err)
		}
	})
}

func TestDisconnectEndsTheStreamsOfOneUser(t *testing.T) {
	h := live.NewHub()
	defer h.Close()
	h.Present(strat, 1, phase, false)
	watching, blocked := h.Watch(strat, owner), h.Watch(strat, guest)
	defer watching.Close()

	h.Disconnect(guest.ID)

	wantEnd(t, blocked)
	blocked.Close()
	if got := next(t, watching).Viewers; len(got) != 0 {
		t.Errorf("viewers = %v, want nobody", got)
	}
}
