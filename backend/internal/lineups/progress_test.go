package lineups_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestProgress(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()
	id := ids[0]

	for _, step := range []struct {
		name   string
		change lineups.ProgressChange
		want   lineups.Progress
	}{
		{"nothing", lineups.ProgressChange{}, lineups.Progress{Status: "new"}},
		{"the status", lineups.ProgressChange{Status: new(dbgen.LearningStatusLearning)}, lineups.Progress{Status: "learning"}},
		{"the favorite", lineups.ProgressChange{Favorite: new(true)}, lineups.Progress{Status: "learning", Favorite: true}},
		{"nothing again", lineups.ProgressChange{}, lineups.Progress{Status: "learning", Favorite: true}},
		{"both", lineups.ProgressChange{Status: new(dbgen.LearningStatusNew), Favorite: new(false)}, lineups.Progress{Status: "new"}},
		{"both again", lineups.ProgressChange{Status: new(dbgen.LearningStatusKnown), Favorite: new(true)}, lineups.Progress{Status: "known", Favorite: true}},
	} {
		if got, err := svc.UpdateProgress(ctx, alice, id, step.change); err != nil || got != step.want {
			t.Errorf("changing %s = %+v, %v, want %+v", step.name, got, err, step.want)
		}
	}

	// It is part of the lineup wherever the owner reads it; the other ones stay new.
	want := func(name string, list []lineups.Lineup) {
		t.Helper()
		for _, l := range list {
			expected := lineups.Progress{Status: "new"}
			if l.ID == id {
				expected = lineups.Progress{Status: "known", Favorite: true}
			}
			if l.Progress == nil || *l.Progress != expected {
				t.Errorf("%s: progress of %s = %+v, want %+v", name, l.Title, l.Progress, expected)
			}
		}
	}
	got, getErr := svc.Get(ctx, alice, id)
	changed, updateErr := svc.Update(ctx, alice, id, valid())
	page, listErr := svc.List(ctx, alice, everything)
	_, inSet, setErr := svc.GetSet(ctx, alice, set.ID)
	if err := errors.Join(getErr, updateErr, listErr, setErr); err != nil {
		t.Fatal(err)
	}
	want("Get", []lineups.Lineup{got})
	want("Update", []lineups.Lineup{changed})
	want("List", page.Lineups)
	want("GetSet", inSet)
}

func TestProgressIsPrivate(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	known := lineups.ProgressChange{Status: new(dbgen.LearningStatusKnown), Favorite: new(true)}
	if _, err := f.svc.UpdateProgress(ctx, alice, f.a.ID, known); err != nil {
		t.Fatal(err)
	}

	for _, viewer := range []uuid.UUID{alice, bobby} {
		_, lineup, lineupErr := f.svc.SharedLineup(ctx, viewer, f.lineupToken)
		_, _, list, setErr := f.svc.SharedSet(ctx, viewer, f.setToken)
		if err := errors.Join(lineupErr, setErr); err != nil {
			t.Fatal(err)
		}
		for _, l := range append(list, lineup) {
			if l.Progress != nil {
				t.Errorf("shared lineup %s has the progress %+v of its owner", l.Title, *l.Progress)
			}
		}
	}

	id, _, err := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	if err != nil {
		t.Fatal(err)
	}
	if l, err := f.svc.Get(ctx, bobby, id); err != nil || *l.Progress != (lineups.Progress{Status: "new"}) {
		t.Errorf("progress of a copy = %+v, %v, want it to start new", l.Progress, err)
	}
	if l, err := f.svc.Get(ctx, bobby, f.a.ID); err != nil || *l.Progress != (lineups.Progress{Status: "new"}) {
		t.Errorf("progress of somebody else = %+v, %v, want it to be new", l.Progress, err)
	}
	if _, err := f.svc.UpdateProgress(ctx, alice, uuid.New(), known); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("an unknown lineup: UpdateProgress() = %v, want ErrNotFound", err)
	}
}

func TestProgressFailures(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	id := mustCreate(t, svc, alice, valid()).ID

	if _, err := svc.UpdateProgress(ctx, alice, id, lineups.ProgressChange{Status: new(dbgen.LearningStatus("lost"))}); !errors.Is(err, lineups.ErrInvalidInput) {
		t.Errorf("an unknown status = %v, want ErrInvalidInput", err)
	}
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := newService(db, newFakeFiles()).UpdateProgress(ctx, alice, id, lineups.ProgressChange{})
		return err
	})
}
