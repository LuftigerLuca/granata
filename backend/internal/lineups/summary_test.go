package lineups_test

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestProgressSummary(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	add := func(owner uuid.UUID, mapSlug string, grenade dbgen.GrenadeType) uuid.UUID {
		in := valid()
		in.Map, in.TargetLayer, in.GrenadeType = mapSlug, "default", grenade
		return mustCreate(t, svc, owner, in).ID
	}
	review := func(id uuid.UUID, dueIn int) {
		if _, err := svc.Review(ctx, alice, id, srs.Good); err != nil {
			t.Fatal(err)
		}
		makeDue(t, pool, id, dueIn)
	}
	if got, err := svc.ProgressSummary(ctx, alice); err != nil || got == nil || len(got) != 0 {
		t.Errorf("without lineups = %#v, %v, want an empty list", got, err)
	}

	add(alice, "nuke", dbgen.GrenadeTypeFlash)
	add(alice, "nuke", dbgen.GrenadeTypeSmoke) // without a row in lineup_progress
	reset := add(alice, "nuke", dbgen.GrenadeTypeSmoke)
	setStatus(t, svc, reset, dbgen.LearningStatusLearning)
	setStatus(t, svc, reset, dbgen.LearningStatusNew)
	setStatus(t, svc, add(alice, "nuke", dbgen.GrenadeTypeSmoke), dbgen.LearningStatusLearning) // due, never reviewed
	review(add(alice, "nuke", dbgen.GrenadeTypeSmoke), 0)                                       // due today
	review(add(alice, "nuke", dbgen.GrenadeTypeSmoke), 1)                                       // due tomorrow
	setStatus(t, svc, add(alice, "nuke", dbgen.GrenadeTypeSmoke), dbgen.LearningStatusKnown)    // known by hand, no plan
	overdue := add(alice, "mirage", dbgen.GrenadeTypeHe)
	setStatus(t, svc, overdue, dbgen.LearningStatusKnown)
	review(overdue, -3)
	add(bobby, "nuke", dbgen.GrenadeTypeMolotov)

	got, err := svc.ProgressSummary(ctx, alice)
	want := []lineups.ProgressCount{
		{Map: "mirage", GrenadeType: "he", Known: 1, Due: 1},
		{Map: "nuke", GrenadeType: "smoke", New: 2, Learning: 3, Known: 1, Due: 2},
		{Map: "nuke", GrenadeType: "flash", New: 1},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("ProgressSummary() = %+v, %v, want %+v", got, err, want)
	}
	due, err := svc.Due(ctx, alice, 200)
	if err != nil || len(due.Lineups) != 3 {
		t.Errorf("Due() has %d lineups, %v, want the 3 of the summary", len(due.Lineups), err)
	}

	if _, err := pool.Exec(ctx, `UPDATE maps SET active = false WHERE slug = 'nuke'`); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.ProgressSummary(ctx, alice); err != nil || !slices.Equal(got, want[:1]) {
		t.Errorf("with Nuke not active = %+v, %v, want only Mirage", got, err)
	}
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := newService(db, newFakeFiles()).ProgressSummary(ctx, alice)
		return err
	})
}
