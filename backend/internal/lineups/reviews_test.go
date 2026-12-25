package lineups_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func inDays(days int) time.Time { return srs.Day(time.Now()).AddDate(0, 0, days) }

// makeDue moves the next review of a lineup to a day relative to today.
func makeDue(t *testing.T, pool *pgxpool.Pool, lineup uuid.UUID, days int) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `UPDATE lineup_progress SET due_on = $2 WHERE lineup_id = $1`, lineup, inDays(days)); err != nil {
		t.Fatal(err)
	}
}

func setStatus(t *testing.T, svc *lineups.Service, lineup uuid.UUID, status dbgen.LearningStatus) lineups.Progress {
	t.Helper()
	p, err := svc.UpdateProgress(context.Background(), alice, lineup, lineups.ProgressChange{Status: &status})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReviewsPlanTheNextOne(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	id := mustCreate(t, svc, alice, valid()).ID
	if _, err := svc.UpdateProgress(ctx, alice, id, lineups.ProgressChange{Favorite: new(true)}); err != nil {
		t.Fatal(err)
	}

	for i, step := range []struct {
		grade  srs.Grade
		status dbgen.LearningStatus
		days   int
	}{
		{srs.Good, "learning", 1}, {srs.Good, "learning", 6}, {srs.Good, "learning", 15}, {srs.Good, "known", 38}, {srs.Again, "learning", 1},
	} {
		got, err := svc.Review(ctx, alice, id, step.grade)
		want := lineups.Progress{Status: step.status, Favorite: true, DueOn: inDays(step.days)}
		if err != nil || got != want {
			t.Fatalf("review %d = %+v, %v, want %+v", i+1, got, err, want)
		}
		if l, err := svc.Get(ctx, alice, id); err != nil || *l.Progress != want {
			t.Errorf("stored after review %d = %+v, %v, want %+v", i+1, l.Progress, err, want)
		}
		makeDue(t, pool, id, 0)
	}
}

func TestReviewsAndTheStatusSetByHand(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	id := mustCreate(t, svc, alice, valid()).ID

	setStatus(t, svc, id, dbgen.LearningStatusKnown)
	if got, err := svc.Review(ctx, alice, id, srs.Hard); err != nil || got.Status != "known" {
		t.Errorf("a passed review of a known lineup = %+v, %v, want it to stay known", got, err)
	}
	if got := setStatus(t, svc, id, dbgen.LearningStatusLearning); !got.DueOn.Equal(inDays(1)) {
		t.Errorf("after choosing learning = %+v, want the plan to stay", got)
	}
	makeDue(t, pool, id, 0)
	if got, err := svc.Review(ctx, alice, id, srs.Good); err != nil || !got.DueOn.Equal(inDays(6)) {
		t.Errorf("the second review = %+v, %v", got, err)
	}

	// Choosing new starts over.
	if got := setStatus(t, svc, id, dbgen.LearningStatusNew); !got.DueOn.IsZero() {
		t.Errorf("after choosing new = %+v, want no plan", got)
	}
	if got, err := svc.Review(ctx, alice, id, srs.Good); err != nil || !got.DueOn.Equal(inDays(1)) {
		t.Errorf("the review after starting over = %+v, %v, want the first interval", got, err)
	}
}

func TestDueLineups(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	ids := map[string]uuid.UUID{}
	add := func(owner uuid.UUID, title string) uuid.UUID {
		in := valid()
		in.Title = title
		ids[title] = mustCreate(t, svc, owner, in).ID
		return ids[title]
	}
	for title, days := range map[string]int{"overdue": -5, "today": 0, "tomorrow": 1} {
		id := add(alice, title)
		if _, err := svc.Review(ctx, alice, id, srs.Good); err != nil {
			t.Fatal(err)
		}
		makeDue(t, pool, id, days)
	}
	add(alice, "new")
	setStatus(t, svc, add(alice, "started"), dbgen.LearningStatusLearning)
	setStatus(t, svc, add(alice, "known by hand"), dbgen.LearningStatusKnown)
	if _, err := svc.Review(ctx, bobby, add(bobby, "Bobby's"), srs.Good); err != nil {
		t.Fatal(err)
	}
	makeDue(t, pool, ids["Bobby's"], 0)

	page, err := svc.Due(ctx, alice, 3)
	if want := []string{"overdue", "today", "started"}; err != nil || page.HasMore || !slices.Equal(titles(page.Lineups), want) {
		t.Errorf("Due() = %v, more %v, %v, want %v", titles(page.Lineups), page.HasMore, err, want)
	}
	if p := page.Lineups[0]; !p.Progress.DueOn.Equal(inDays(-5)) || !slices.Equal(p.Tags, []string{"b-site", "retake"}) {
		t.Errorf("the first one = %+v, want a complete lineup", p)
	}
	page, err = svc.Due(ctx, alice, 2)
	if err != nil || !page.HasMore || len(page.Lineups) != 2 {
		t.Errorf("Due() with a limit = %v, more %v, %v", titles(page.Lineups), page.HasMore, err)
	}

	if _, err := pool.Exec(ctx, `UPDATE maps SET active = false WHERE slug = $1`, valid().Map); err != nil {
		t.Fatal(err)
	}
	if page, err = svc.Due(ctx, alice, 3); err != nil || len(page.Lineups) != 0 {
		t.Errorf("Due() on a map that is not active = %v, %v, want none", titles(page.Lineups), err)
	}
}

func TestReviewFailures(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	id := mustCreate(t, svc, alice, valid()).ID

	if _, err := svc.Review(ctx, alice, id, "perfect"); !errors.Is(err, lineups.ErrInvalidInput) {
		t.Errorf("an unknown grade = %v, want ErrInvalidInput", err)
	}
	for name, target := range map[string][2]uuid.UUID{"somebody else": {bobby, id}, "an unknown lineup": {alice, uuid.New()}} {
		if _, err := svc.Review(ctx, target[0], target[1], srs.Good); !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s: Review() = %v, want ErrNotFound", name, err)
		}
	}
	for _, limit := range []int{0, 201} {
		if _, err := svc.Due(ctx, alice, limit); !errors.Is(err, lineups.ErrInvalidInput) {
			t.Errorf("limit %d = %v, want ErrInvalidInput", limit, err)
		}
	}
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := newService(db, newFakeFiles()).Review(ctx, alice, id, srs.Good)
		return err
	})
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := newService(db, newFakeFiles()).Due(ctx, alice, 1)
		return err
	})
}
