package lineups_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestFavorites(t *testing.T) {
	svc, set, ids := setFixture(t)
	ctx := context.Background()
	id := ids[0]

	// Doing it twice changes nothing.
	for _, favorite := range []bool{true, true, false, false, true} {
		if err := svc.SetFavorite(ctx, alice, id, favorite); err != nil {
			t.Fatalf("SetFavorite(%v) = %v", favorite, err)
		}
		if l, err := svc.Get(ctx, member(alice), id); err != nil || l.Favorite == nil || *l.Favorite != favorite {
			t.Fatalf("favorite after SetFavorite(%v) = %v, %v", favorite, l.Favorite, err)
		}
	}

	// It is part of the lineup wherever the user reads it; the other ones are none.
	got, getErr := svc.Get(ctx, member(alice), id)
	changed, updateErr := svc.Update(ctx, member(alice), id, valid())
	page, listErr := svc.List(ctx, member(alice), everything)
	_, inSet, setErr := svc.GetSet(ctx, member(alice), set.ID)
	if err := errors.Join(getErr, updateErr, listErr, setErr); err != nil {
		t.Fatal(err)
	}
	for name, list := range map[string][]lineups.Lineup{
		"Get": {got}, "Update": {changed}, "List": page.Lineups, "GetSet": inSet,
	} {
		for _, l := range list {
			if l.Favorite == nil || *l.Favorite != (l.ID == id) {
				t.Errorf("%s: favorite of %s = %v, want %v", name, l.Title, l.Favorite, l.ID == id)
			}
		}
	}
}

func TestFavoritesArePrivate(t *testing.T) {
	f := newCopyFixture(t)
	ctx := context.Background()
	if err := f.svc.SetFavorite(ctx, alice, f.a.ID, true); err != nil {
		t.Fatal(err)
	}

	for _, viewer := range []uuid.UUID{alice, bobby} {
		_, lineup, lineupErr := f.svc.SharedLineup(ctx, viewer, f.lineupToken)
		_, _, list, setErr := f.svc.SharedSet(ctx, viewer, f.setToken)
		if err := errors.Join(lineupErr, setErr); err != nil {
			t.Fatal(err)
		}
		for _, l := range append(list, lineup) {
			if l.Favorite != nil {
				t.Errorf("shared lineup %s says whether it is a favorite of its owner", l.Title)
			}
		}
	}

	id, _, err := f.svc.CopySharedLineup(ctx, bobby, f.lineupToken)
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]uuid.UUID{"a copy": id, "a favorite of somebody else": f.a.ID} {
		if l, err := f.svc.Get(ctx, member(bobby), id); err != nil || *l.Favorite {
			t.Errorf("%s: favorite = %v, %v, want false", name, *l.Favorite, err)
		}
	}

	// Everybody can mark the lineups of others.
	if err := f.svc.SetFavorite(ctx, bobby, f.a.ID, true); err != nil {
		t.Errorf("SetFavorite() of a lineup of somebody else = %v", err)
	}
	if err := f.svc.SetFavorite(ctx, alice, uuid.New(), true); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("SetFavorite() of an unknown lineup = %v, want ErrNotFound", err)
	}
}

func TestListFavorites(t *testing.T) {
	svc := filterFixture(t)
	ctx := context.Background()
	page, err := svc.List(ctx, member(alice), everything)
	if err != nil {
		t.Fatal(err)
	}
	mark := func(user uuid.UUID, marked ...string) {
		for _, l := range page.Lineups {
			if slices.Contains(marked, l.Title) {
				if err := svc.SetFavorite(ctx, user, l.ID, true); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	mark(alice, "Window", "Vent", "Window of Bobby")
	mark(bobby, "Window", "Short")

	for name, tt := range map[string]struct {
		viewer uuid.UUID
		filter lineups.Filter
		want   []string
	}{
		"own and foreign lineups":     {alice, lineups.Filter{}, []string{"Window of Bobby", "Vent", "Window"}},
		"the favorites of the viewer": {bobby, lineups.Filter{}, []string{"Short", "Window"}},
		"only mine":                   {alice, lineups.Filter{Mine: true}, []string{"Vent", "Window"}},
		"map, tag and text":           {alice, lineups.Filter{Map: "mirage", Tags: []string{"mid"}, Search: "window"}, []string{"Window"}},
		"without a match":             {bobby, lineups.Filter{Mine: true}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			tt.filter.Limit, tt.filter.Favorite = 200, true
			page, err := svc.List(ctx, member(tt.viewer), tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if got := titles(page.Lineups); !slices.Equal(got, tt.want) {
				t.Errorf("titles = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFavoriteFailures(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	id := mustCreate(t, svc, alice, valid()).ID

	for _, favorite := range []bool{true, false} {
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			return newService(db, newFakeFiles()).SetFavorite(ctx, alice, id, favorite)
		})
	}
}
