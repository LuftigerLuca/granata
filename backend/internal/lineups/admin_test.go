package lineups_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

func TestAdminsChangeTheContentOfOthers(t *testing.T) {
	ctx := context.Background()
	f := newCopyFixture(t)
	admin := access.User{ID: bobby, Admin: true}

	in := valid()
	in.Title = "Better title"
	got, err := f.svc.Update(ctx, admin, f.a.ID, in)
	if err != nil || got.Title != "Better title" || got.OwnerID != alice || got.Owner != "alice" || !got.Editable {
		t.Fatalf("Update() = %+v, %v, want the changed lineup of alice", got, err)
	}
	media, err := f.svc.AddMedia(ctx, admin, f.a.ID, picture)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.DeleteMedia(ctx, admin, f.a.ID, media.ID); err != nil {
		t.Errorf("DeleteMedia() = %v", err)
	}

	set, err := f.svc.UpdateSet(ctx, admin, f.set.ID, lineups.SetInput{Name: "Renamed"})
	if err != nil || set.Name != "Renamed" || set.Owner != "alice" || !set.Editable {
		t.Fatalf("UpdateSet() = %+v, %v, want the changed set of alice", set, err)
	}
	if err := errors.Join(
		f.svc.SortSet(ctx, admin, f.set.ID, []uuid.UUID{f.a.ID, f.b.ID}),
		f.svc.RemoveFromSet(ctx, admin, f.set.ID, f.b.ID),
		f.svc.AddToSet(ctx, admin, f.set.ID, f.b.ID),
	); err != nil {
		t.Errorf("changing the lineups of the set = %v", err)
	}

	// A share is only the owner's, and what it shows cannot be changed there.
	if _, err := f.svc.ShareLineup(ctx, bobby, f.b.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("ShareLineup() = %v, want ErrNotFound", err)
	}
	_, shared, err := f.svc.SharedLineup(ctx, alice, f.lineupToken)
	_, sharedSet, inSet, setErr := f.svc.SharedSet(ctx, alice, f.setToken)
	if err := errors.Join(err, setErr); err != nil || shared.Editable || sharedSet.Editable || inSet[0].Editable {
		t.Errorf("shared content is editable: %v", err)
	}

	if err := errors.Join(f.svc.DeleteSet(ctx, admin, f.set.ID), f.svc.Delete(ctx, admin, f.a.ID)); err != nil {
		t.Errorf("deleting = %v", err)
	}
	if len(f.files.files) != 0 {
		t.Errorf("files = %v, want none", f.files.files)
	}
}

func TestWhatIsOnAnInactiveMapIsHidden(t *testing.T) {
	ctx := context.Background()
	f := newCopyFixture(t)
	setActive := func(active bool) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, `UPDATE maps SET active = $1 WHERE slug = 'nuke'`, active); err != nil {
			t.Fatal(err)
		}
	}
	visible := func() (int, int, int) {
		t.Helper()
		page, err := f.svc.List(ctx, member(alice), everything)
		sets, setErr := f.svc.ListSets(ctx, member(alice))
		tags, tagErr := f.svc.Tags(ctx, "")
		if err := errors.Join(err, setErr, tagErr); err != nil {
			t.Fatal(err)
		}
		return len(page.Lineups), len(sets), len(tags)
	}

	setActive(false)
	if l, s, tags := visible(); l+s+tags != 0 {
		t.Errorf("visible: %d lineups, %d sets, %d tags, want none", l, s, tags)
	}
	_, err := f.svc.Get(ctx, member(alice), f.a.ID)
	_, _, setErr := f.svc.GetSet(ctx, member(alice), f.set.ID)
	_, _, copyErr := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	_, _, copySetErr := f.svc.CopySharedSet(ctx, bobby, f.setToken)
	for _, err := range []error{err, setErr, copyErr, copySetErr} {
		if !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("reading or copying = %v, want ErrNotFound", err)
		}
	}

	setActive(true)
	if l, s, tags := visible(); l != 2 || s != 1 || tags != 2 {
		t.Errorf("visible again: %d lineups, %d sets, %d tags, want 2, 1 and 2", l, s, tags)
	}
	if _, inSet, err := f.svc.GetSet(ctx, member(alice), f.set.ID); err != nil || len(inSet) != 2 {
		t.Errorf("the set has %d lineups, %v, want 2", len(inSet), err)
	}
}
