package lineups_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

// copyFixture is a shared set of Alice with the lineups A (shared as well, one
// screenshot) and B.
type copyFixture struct {
	svc                   *lineups.Service
	files                 *fakeFiles
	pool                  *pgxpool.Pool
	set                   lineups.Set
	a, b                  lineups.Lineup
	lineupToken, setToken string
}

func newCopyFixture(t *testing.T) copyFixture {
	t.Helper()
	ctx := context.Background()
	_, pool := fixture(t)
	f := copyFixture{files: newFakeFiles(), pool: pool}
	f.svc = newService(pool, f.files)
	inA, inB := valid(), valid()
	inA.Title, inB.Title = "A", "B"
	f.a, f.b = mustCreate(t, f.svc, alice, inA), mustCreate(t, f.svc, alice, inB)
	mustAdd(t, f.svc, f.a.ID, "picture")
	var err, setErr error
	if f.set, err = f.svc.CreateSet(ctx, alice, "nuke", lineups.SetInput{Name: "Execute", Description: "Fast."}); err != nil {
		t.Fatal(err)
	}
	f.lineupToken, err = f.svc.ShareLineup(ctx, alice, f.a.ID)
	f.setToken, setErr = f.svc.ShareSet(ctx, alice, f.set.ID)
	// B before A, to see that the order is kept.
	if err := errors.Join(err, setErr, f.svc.AddToSet(ctx, member(alice), f.set.ID, f.b.ID), f.svc.AddToSet(ctx, member(alice), f.set.ID, f.a.ID)); err != nil {
		t.Fatal(err)
	}
	return f
}

func count(t *testing.T, svc *lineups.Service, owner uuid.UUID) int {
	t.Helper()
	page, err := svc.List(context.Background(), member(owner), mine)
	if err != nil {
		t.Fatal(err)
	}
	return len(page.Lineups)
}

func TestCopyingALineup(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()

	id, created, err := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	if err != nil || !created || id == f.a.ID {
		t.Fatalf("CopySharedLineup() = %v, %v, %v", id, created, err)
	}
	got, err := f.svc.Get(ctx, member(bobby), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.CopiedFrom != "alice" || got.Title != "A" || got.Description != f.a.Description || got.Map != f.a.Map ||
		got.ThrowLayer != f.a.ThrowLayer || got.TargetLayer != f.a.TargetLayer || got.GrenadeType != f.a.GrenadeType ||
		got.Side != f.a.Side || got.Technique != f.a.Technique || got.Strength != f.a.Strength ||
		!samePosition(got.Throw, f.a.Throw) || !samePosition(got.Target, f.a.Target) || got.Pitch != f.a.Pitch || got.Yaw != f.a.Yaw ||
		!slices.Equal(got.Tags, f.a.Tags) || len(got.Media) != 1 {
		t.Errorf("copy = %+v, want the data of %+v", got, f.a)
	}
	if token, err := f.svc.LineupShare(ctx, bobby, id); err != nil || token != "" {
		t.Errorf("the copy has the share %q, %v, want it to be private", token, err)
	}

	// The share says where the lineup is in the library of the visitor.
	for viewer, want := range map[uuid.UUID]uuid.NullUUID{
		alice: {UUID: f.a.ID, Valid: true}, bobby: {UUID: id, Valid: true}, uuid.New(): {},
	} {
		if share, _, err := f.svc.SharedLineup(ctx, viewer, f.lineupToken); err != nil || share.LibraryID != want {
			t.Errorf("SharedLineup() of %v = %+v, %v, want the library id %v", viewer, share, err, want)
		}
	}

	// The copy keeps its data and its image when the source is gone, and its origin when it changes.
	if err := f.svc.Delete(ctx, member(alice), f.a.ID); err != nil {
		t.Fatal(err)
	}
	if data, err := f.svc.ReadMedia(ctx, id, got.Media[0].ID); err != nil || string(data) != "normalized picture" {
		t.Errorf("image of the copy = %q, %v", data, err)
	}
	if changed, err := f.svc.Update(ctx, member(bobby), id, valid()); err != nil || changed.CopiedFrom != "alice" {
		t.Errorf("the changed copy = %+v, %v, want it to keep its origin", changed, err)
	}
}

func TestCopyingASet(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	// Bobby already has A, with a title of his own.
	copyOfA, _, err := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	if err != nil {
		t.Fatal(err)
	}
	in := valid()
	in.Title = "My A"
	if _, err := f.svc.Update(ctx, member(bobby), copyOfA, in); err != nil {
		t.Fatal(err)
	}

	id, created, err := f.svc.CopySharedSet(ctx, bobby, f.setToken)
	if err != nil || !created || id == f.set.ID {
		t.Fatalf("CopySharedSet() = %v, %v, %v", id, created, err)
	}
	set, list, err := f.svc.GetSet(ctx, member(bobby), id)
	if err != nil || set.Map != "nuke" || set.Name != "Execute" || set.Description != "Fast." || set.CopiedFrom != "alice" {
		t.Errorf("copy = %+v, %v", set, err)
	}
	if !slices.Equal(titles(list), []string{"B", "My A"}) || list[1].ID != copyOfA || list[0].CopiedFrom != "alice" || list[0].OwnerID != bobby {
		t.Errorf("lineups of the copy = %+v, want a copy of B and the A that was there", list)
	}
	if n := count(t, f.svc, bobby); n != 2 {
		t.Errorf("Bobby has %d lineups, want 2", n)
	}
	if share, _, _, err := f.svc.SharedSet(ctx, bobby, f.setToken); err != nil || share.LibraryID.UUID != id {
		t.Errorf("SharedSet() = %+v, %v, want the copy as library id", share, err)
	}
	checkSetLineups(t, f.svc, f.set.ID, "B", "A")
}

// A copy can move to another map as long as it is in no set.
func TestCopyingASetReplacesACopyOnAnotherMap(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	moved, _, err := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Update(ctx, member(bobby), moved, onMirage()); err != nil {
		t.Fatal(err)
	}

	id, _, err := f.svc.CopySharedSet(ctx, bobby, f.setToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, list, err := f.svc.GetSet(ctx, member(bobby), id); err != nil || !slices.Equal(titles(list), []string{"B", "A"}) || list[1].ID == moved {
		t.Errorf("lineups of the copy = %+v, %v, want new copies of B and A", list, err)
	}
	if kept, err := f.svc.Get(ctx, member(bobby), moved); err != nil || kept.Map != "mirage" || kept.CopiedFrom != "" {
		t.Errorf("the moved copy = %+v, %v, want it kept as an own lineup", kept, err)
	}
}

func TestNothingIsCopiedTwice(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()

	// In this order: a copy of the set brings a copy of the lineup along.
	for _, tc := range []struct {
		name     string
		copy     func(user uuid.UUID) (uuid.UUID, bool, error)
		original uuid.UUID
	}{
		{"lineup", func(u uuid.UUID) (uuid.UUID, bool, error) { return f.svc.CopySharedLineup(ctx, u, f.lineupToken) }, f.a.ID},
		{"set", func(u uuid.UUID) (uuid.UUID, bool, error) { return f.svc.CopySharedSet(ctx, u, f.setToken) }, f.set.ID},
	} {
		if id, created, err := tc.copy(alice); err != nil || created || id != tc.original {
			t.Errorf("%s: a copy by the owner = %v, %v, %v, want the original", tc.name, id, created, err)
		}

		var wg sync.WaitGroup
		ids, news, errs := make([]uuid.UUID, 4), make([]bool, 4), make([]error, 4)
		for i := range ids {
			wg.Go(func() { ids[i], news[i], errs[i] = tc.copy(bobby) })
		}
		wg.Wait()
		created := 0
		for i := range ids {
			if errs[i] != nil || ids[i] != ids[0] {
				t.Errorf("%s: copy %d = %v, %v, want %v like the others", tc.name, i, ids[i], errs[i], ids[0])
			}
			if news[i] {
				created++
			}
		}
		if created != 1 {
			t.Errorf("%s: %d of the copies are new, want 1", tc.name, created)
		}
	}
	if n := count(t, f.svc, alice); n != 2 {
		t.Errorf("Alice has %d lineups, want 2", n)
	}
}

func TestCopyingNeedsAValidToken(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	if err := errors.Join(f.svc.UnshareLineup(ctx, alice, f.a.ID), f.svc.UnshareSet(ctx, alice, f.set.ID)); err != nil {
		t.Fatal(err)
	}

	for _, token := range []string{f.lineupToken, f.setToken, "", "a\x00b"} {
		_, _, lineupErr := f.svc.CopySharedLineup(ctx, bobby, token)
		_, _, setErr := f.svc.CopySharedSet(ctx, bobby, token)
		if !errors.Is(lineupErr, lineups.ErrNotFound) || !errors.Is(setErr, lineups.ErrNotFound) {
			t.Errorf("%q: %v and %v, want ErrNotFound", token, lineupErr, setErr)
		}
	}
	if n := count(t, f.svc, bobby); n != 0 {
		t.Errorf("Bobby has %d lineups, want none", n)
	}
}

func TestAFailedCopyLeavesNothingBehind(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	copySet := func(s *lineups.Service) error { _, _, err := s.CopySharedSet(ctx, bobby, f.setToken); return err }
	check := func(t *testing.T, files int) {
		t.Helper()
		if n := count(t, f.svc, bobby); n != 0 || len(f.files.files) != files {
			t.Errorf("%d lineups and the files %v are left", n, f.files.files)
		}
	}

	f.files.writeErr = errDisk
	if err := copySet(f.svc); !errors.Is(err, errDisk) || !errors.Is(err, lineups.ErrStorage) {
		t.Errorf("a full disk = %v, want its error", err)
	}
	f.files.writeErr = nil
	check(t, 1)

	stored := f.files.files
	f.files.files = map[string]string{}
	if err := copySet(f.svc); !errors.Is(err, errNoFile) || !errors.Is(err, lineups.ErrStorage) {
		t.Errorf("a missing file = %v, want its error", err)
	}
	check(t, 0)
	f.files.files = stored

	for failAt := 1; ; failAt++ {
		db := &testutil.FaultDB{Pool: f.pool, FailAt: failAt}
		err := copySet(newService(db, f.files))
		if db.Calls < failAt {
			if err != nil {
				t.Errorf("without a fault = %v", err)
			}
			break
		}
		if !errors.Is(err, testutil.ErrInjected) {
			t.Fatalf("fault %d = %v, want it reported", failAt, err)
		}
		check(t, 1)
	}

	// The set is there now, so this is about the lineup alone.
	if _, err := f.pool.Exec(ctx, `DELETE FROM lineups WHERE owner_id = $1`, bobby); err != nil {
		t.Fatal(err)
	}
	testutil.SweepDBFaults(t, f.pool, func(db *testutil.FaultDB) error {
		_, _, err := newService(db, f.files).CopySharedLineup(ctx, bobby, f.lineupToken)
		return err
	})
}

func TestOnlyTwoCopiesRunAtTheSameTime(t *testing.T) {
	f := newCopyFixture(t)
	const carol = "00000000-0000-0000-0000-0000000000c3"
	if _, err := f.pool.Exec(context.Background(), `INSERT INTO users (id, username, password_hash) VALUES ($1, 'carol', 'hash')`, carol); err != nil {
		t.Fatal(err)
	}
	started, finish := make(chan struct{}), make(chan struct{})
	slow := newService(f.pool, hookedFiles{&lockedFiles{fakeFiles: f.files}, func(context.Context) { started <- struct{}{}; <-finish }})

	var wg sync.WaitGroup
	for _, user := range []uuid.UUID{bobby, uuid.MustParse(carol)} {
		wg.Go(func() {
			if _, _, err := slow.CopySharedLineup(context.Background(), user, f.lineupToken); err != nil {
				t.Errorf("CopySharedLineup() = %v", err)
			}
		})
		<-started
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, _, err := slow.CopySharedLineup(ctx, alice, f.lineupToken); !errors.Is(err, lineups.ErrStorage) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a third copy = %v, want it to wait and then ErrStorage", err)
	}
	close(finish)
	wg.Wait()
	if _, created, err := slow.CopySharedLineup(context.Background(), alice, f.lineupToken); err != nil || created {
		t.Errorf("a copy after them = %v, %v, want the lineup of the owner", created, err)
	}
}
