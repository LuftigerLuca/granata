package lineups_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func mustCreateSet(t *testing.T, svc *lineups.Service, owner uuid.UUID, name string) lineups.Set {
	t.Helper()
	set, err := svc.CreateSet(context.Background(), owner, "nuke", lineups.SetInput{Name: name})
	if err != nil {
		t.Fatalf("CreateSet() = %v", err)
	}
	return set
}

// setFixture is a set of Alice with the lineups A, B and C.
func setFixture(t *testing.T) (*lineups.Service, lineups.Set, []uuid.UUID) {
	t.Helper()
	svc, _ := fixture(t)
	set := mustCreateSet(t, svc, alice, "Execute")
	var ids []uuid.UUID
	for _, title := range []string{"A", "B", "C"} {
		in := valid()
		in.Title = title
		l := mustCreate(t, svc, alice, in)
		if err := svc.AddToSet(context.Background(), member(alice), set.ID, l.ID); err != nil {
			t.Fatalf("AddToSet() = %v", err)
		}
		ids = append(ids, l.ID)
	}
	return svc, set, ids
}

func checkSetLineups(t *testing.T, svc *lineups.Service, set uuid.UUID, want ...string) {
	t.Helper()
	got, list, err := svc.GetSet(context.Background(), member(alice), set)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(titles(list), want) || got.LineupCount != len(want) {
		t.Errorf("lineups = %v (count %d), want %v", titles(list), got.LineupCount, want)
	}
}

func TestSetsAreCreatedChangedListedAndDeleted(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()
	his := mustCreateSet(t, svc, bobby, "Bobby's")
	his.Owner, his.Editable = "bobby", false // as Alice sees it
	newer := mustCreateSet(t, svc, alice, "  Retake ")
	if newer.Map != "nuke" || newer.Name != "Retake" || newer.LineupCount != 0 || newer.CreatedAt.IsZero() {
		t.Errorf("CreateSet() = %+v, want a trimmed name and no lineups", newer)
	}

	changed, err := svc.UpdateSet(ctx, member(alice), set.ID, lineups.SetInput{Name: " A execute ", Description: "Fast."})
	if err != nil || changed.ID != set.ID || changed.Map != "nuke" || changed.Name != "A execute" || changed.Description != "Fast." ||
		changed.LineupCount != 3 || !changed.UpdatedAt.After(set.UpdatedAt) || !changed.CreatedAt.Equal(set.CreatedAt) {
		t.Errorf("UpdateSet() = %+v, %v", changed, err)
	}

	list, err := svc.ListSets(ctx, member(alice))
	if err != nil || !slices.Equal(list, []lineups.Set{newer, his, changed}) {
		t.Errorf("ListSets() = %+v, %v, want the sets of everybody, the newest first", list, err)
	}

	if err := svc.DeleteSet(ctx, member(alice), set.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.GetSet(ctx, member(alice), set.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("GetSet() after deleting = %v, want ErrNotFound", err)
	}
	if _, err := svc.Get(ctx, member(alice), ids[0]); err != nil {
		t.Errorf("the lineup of a deleted set: %v, want it kept", err)
	}
}

func TestTheLineupsOfASet(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()
	a, b, c := ids[0], ids[1], ids[2]
	checkSetLineups(t, svc, set.ID, "A", "B", "C")

	if err := svc.SortSet(ctx, member(alice), set.ID, []uuid.UUID{c, a, b}); err != nil {
		t.Fatal(err)
	}
	checkSetLineups(t, svc, set.ID, "C", "A", "B")

	if err := svc.AddToSet(ctx, member(alice), set.ID, c); err != nil {
		t.Errorf("adding a lineup twice = %v, want no error", err)
	}
	checkSetLineups(t, svc, set.ID, "C", "A", "B")

	if err := svc.RemoveFromSet(ctx, member(alice), set.ID, a); err != nil {
		t.Fatal(err)
	}
	checkSetLineups(t, svc, set.ID, "C", "B")
	if err := svc.RemoveFromSet(ctx, member(alice), set.ID, a); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("removing it again = %v, want ErrNotFound", err)
	}
	if err := svc.AddToSet(ctx, member(alice), set.ID, a); err != nil {
		t.Fatal(err)
	}
	checkSetLineups(t, svc, set.ID, "C", "B", "A")

	// A deleted lineup leaves its sets.
	if err := svc.Delete(ctx, member(alice), b); err != nil {
		t.Fatal(err)
	}
	checkSetLineups(t, svc, set.ID, "C", "A")
}

func TestAnOrderHasToNameEveryLineupOnce(t *testing.T) {
	svc, set, ids := setFixture(t)
	a, b, c := ids[0], ids[1], ids[2]

	for name, order := range map[string][]uuid.UUID{
		"nothing":  nil,
		"one less": {a, b},
		"twice":    {a, b, b},
		"one more": {a, b, c, uuid.New()},
		"another":  {a, b, uuid.New()},
	} {
		if err := svc.SortSet(context.Background(), member(alice), set.ID, order); !errors.Is(err, lineups.ErrInvalidInput) {
			t.Errorf("%s: SortSet() = %v, want ErrInvalidInput", name, err)
		}
	}
	checkSetLineups(t, svc, set.ID, "A", "B", "C")
}

func TestOnlyTheOwnerCanChangeASet(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()

	for name, op := range map[string]func(owner, set uuid.UUID) error{
		"update": func(o, s uuid.UUID) error {
			_, err := svc.UpdateSet(ctx, member(o), s, lineups.SetInput{Name: "X"})
			return err
		},
		"delete": func(o, s uuid.UUID) error { return svc.DeleteSet(ctx, member(o), s) },
		"add":    func(o, s uuid.UUID) error { return svc.AddToSet(ctx, member(o), s, ids[0]) },
		"remove": func(o, s uuid.UUID) error { return svc.RemoveFromSet(ctx, member(o), s, ids[0]) },
		"sort":   func(o, s uuid.UUID) error { return svc.SortSet(ctx, member(o), s, ids) },
	} {
		if err := op(bobby, set.ID); !errors.Is(err, lineups.ErrForbidden) {
			t.Errorf("%s by somebody else = %v, want ErrForbidden", name, err)
		}
		if err := op(alice, uuid.New()); !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s of an unknown set = %v, want ErrNotFound", name, err)
		}
	}
	checkSetLineups(t, svc, set.ID, "A", "B", "C")

	if got, _, err := svc.GetSet(ctx, member(bobby), set.ID); err != nil || got.Owner != "alice" || got.Editable {
		t.Errorf("GetSet() by somebody else = %+v, %v, want to read it", got, err)
	}
	if err := svc.AddToSet(ctx, member(alice), set.ID, uuid.New()); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("adding an unknown lineup = %v, want ErrNotFound", err)
	}
}

func TestTheNumberOfLineupsInASetIsLimited(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	set := mustCreateSet(t, svc, alice, "Everything")
	first := mustCreate(t, svc, alice, valid())
	// Copies of the first lineup, all of them in the set.
	if _, err := pool.Exec(ctx, `
		WITH copies AS (
			INSERT INTO lineups (owner_id, map_id, throw_layer_id, target_layer_id, title, grenade_type, side, technique, strength,
				throw_x, throw_y, target_x, target_y, pitch, yaw)
			SELECT owner_id, map_id, throw_layer_id, target_layer_id, title, grenade_type, side, technique, strength,
				throw_x, throw_y, target_x, target_y, pitch, yaw
			FROM lineups, generate_series(1, $2) WHERE id = $3
			RETURNING id, map_id
		)
		INSERT INTO lineup_set_items (set_id, lineup_id, map_id, position) SELECT $1, id, map_id, row_number() OVER () FROM copies`,
		set.ID, lineups.MaxSetLineups, first.ID); err != nil {
		t.Fatal(err)
	}

	if err := svc.AddToSet(ctx, member(alice), set.ID, first.ID); !errors.Is(err, lineups.ErrSetFull) {
		t.Errorf("AddToSet() = %v, want ErrSetFull", err)
	}
}

func TestSetValidation(t *testing.T) {
	svc, _ := fixture(t)
	ctx := context.Background()
	set := mustCreateSet(t, svc, alice, strings.Repeat("ä", 120))

	for name, in := range map[string]lineups.SetInput{
		"blank name":           {Name: " \n"},
		"name too long":        {Name: strings.Repeat("ä", 121)},
		"description too long": {Name: "X", Description: strings.Repeat("ä", 4001)},
		"NUL in the name":      {Name: "a\x00b"},
		"NUL in the text":      {Name: "X", Description: "\x00"},
	} {
		if _, err := svc.CreateSet(ctx, alice, "nuke", in); !errors.Is(err, lineups.ErrInvalidInput) {
			t.Errorf("%s: CreateSet() = %v, want ErrInvalidInput", name, err)
		}
		if _, err := svc.UpdateSet(ctx, member(alice), set.ID, in); !errors.Is(err, lineups.ErrInvalidInput) {
			t.Errorf("%s: UpdateSet() = %v, want ErrInvalidInput", name, err)
		}
	}
}

func TestASetNeedsAKnownMap(t *testing.T) {
	svc, pool := fixture(t)
	if _, err := pool.Exec(context.Background(), `UPDATE maps SET active = false WHERE slug = 'train'`); err != nil {
		t.Fatal(err)
	}
	for slug, want := range map[string]string{
		"":         `unknown map ""`,
		"atlantis": `unknown map "atlantis"`,
		"train":    `unknown map "train"`,
		"a\x00b":   "the map is not valid text",
	} {
		_, err := svc.CreateSet(context.Background(), alice, slug, lineups.SetInput{Name: "X"})
		if !errors.Is(err, lineups.ErrInvalidInput) || !strings.Contains(err.Error(), want) {
			t.Errorf("CreateSet() for the map %q = %v, want ErrInvalidInput containing %q", slug, err, want)
		}
	}
}

func onMirage() lineups.Input {
	in := valid()
	in.Map, in.TargetLayer, in.Title = "mirage", "default", "Window"
	return in
}

func TestASetOnlyHasLineupsOfItsMap(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()
	other := mustCreate(t, svc, alice, onMirage())

	if err := svc.AddToSet(ctx, member(alice), set.ID, other.ID); !errors.Is(err, lineups.ErrOtherMap) {
		t.Errorf("AddToSet() of a lineup on another map = %v, want ErrOtherMap", err)
	}
	if _, err := svc.Update(ctx, member(alice), ids[0], onMirage()); !errors.Is(err, lineups.ErrInSet) {
		t.Errorf("Update() with another map = %v, want ErrInSet", err)
	}
	checkSetLineups(t, svc, set.ID, "A", "B", "C")

	in := valid()
	in.Title = "A2"
	if _, err := svc.Update(ctx, member(alice), ids[0], in); err != nil {
		t.Errorf("Update() on the same map = %v, want no error", err)
	}
	checkSetLineups(t, svc, set.ID, "A2", "B", "C")

	if err := svc.RemoveFromSet(ctx, member(alice), set.ID, ids[0]); err != nil {
		t.Fatal(err)
	}
	if moved, err := svc.Update(ctx, member(alice), ids[0], onMirage()); err != nil || moved.Map != "mirage" {
		t.Errorf("Update() outside of sets = %+v, %v, want it on the other map", moved, err)
	}
}

func TestADatabaseFailureOfASetIsReported(t *testing.T) {
	_, pool := fixture(t)
	ctx := context.Background()
	seed := newService(pool, newFakeFiles())
	set := mustCreateSet(t, seed, alice, "Execute")
	lineup := mustCreate(t, seed, alice, valid())
	in := lineups.SetInput{Name: "X"}

	// In this order: add, use, remove, delete.
	for _, step := range []struct {
		name string
		op   func(*lineups.Service) error
	}{
		{"create", func(s *lineups.Service) error { _, err := s.CreateSet(ctx, alice, "nuke", in); return err }},
		{"update", func(s *lineups.Service) error { _, err := s.UpdateSet(ctx, member(alice), set.ID, in); return err }},
		{"list", func(s *lineups.Service) error { _, err := s.ListSets(ctx, member(alice)); return err }},
		{"add", func(s *lineups.Service) error { return s.AddToSet(ctx, member(alice), set.ID, lineup.ID) }},
		{"get", func(s *lineups.Service) error { _, _, err := s.GetSet(ctx, member(alice), set.ID); return err }},
		{"sort", func(s *lineups.Service) error { return s.SortSet(ctx, member(alice), set.ID, []uuid.UUID{lineup.ID}) }},
		{"remove", func(s *lineups.Service) error { return s.RemoveFromSet(ctx, member(alice), set.ID, lineup.ID) }},
		{"delete", func(s *lineups.Service) error { return s.DeleteSet(ctx, member(alice), set.ID) }},
	} {
		t.Run(step.name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return step.op(newService(db, newFakeFiles())) })
		})
	}
}
