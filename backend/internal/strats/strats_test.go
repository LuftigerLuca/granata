package strats_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

var (
	alice = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	bobby = uuid.MustParse("00000000-0000-0000-0000-0000000000b2")
	ctx   = context.Background()
)

// noFiles stands in for the storage of the lineups, which have no images here.
type noFiles struct{ lineups.Files }

// fixture is a seeded database with two users.
func fixture(t *testing.T) (*strats.Service, *lineups.Service, *pgxpool.Pool) {
	t.Helper()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for id, name := range map[uuid.UUID]string{alice: "alice", bobby: "bobby"} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, username, password_hash) VALUES ($1, $2, 'hash')`, id, name); err != nil {
			t.Fatal(err)
		}
	}
	return strats.NewService(pool), lineups.NewService(pool, noFiles{}, nil), pool
}

// member is a user without the admin role.
func member(id uuid.UUID) access.User { return access.User{ID: id} }

func input(mapSlug string, side dbgen.TeamSide, name string) strats.New {
	return strats.New{Map: mapSlug, Side: side, Text: strats.Text{Name: name}}
}

func mustCreate(t *testing.T, svc *strats.Service, owner uuid.UUID, in strats.New) strats.Strat {
	t.Helper()
	s, err := svc.Create(ctx, owner, in, stratplan.New())
	if err != nil {
		t.Fatalf("Create() = %v", err)
	}
	return s
}

func lineupInput(mapSlug string) lineups.Input {
	in := lineups.Input{
		Map: mapSlug, ThrowLayer: "default", TargetLayer: "default", Title: "Vent smoke",
		GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
		Throw: lineups.Position{X: 1, Y: 2}, Target: lineups.Position{X: 3, Y: 4},
	}
	if mapSlug == "nuke" {
		in.TargetLayer = "lower"
	}
	return in
}

func mustLineup(t *testing.T, svc *lineups.Service, owner uuid.UUID, mapSlug string) uuid.UUID {
	t.Helper()
	l, err := svc.Create(ctx, owner, lineupInput(mapSlug))
	if err != nil {
		t.Fatal(err)
	}
	return l.ID
}

// planWith is a plan on Nuke with everything in it and a throw of the lineup.
func planWith(lineup uuid.UUID) stratplan.Plan {
	p := stratplan.New()
	p.Players[0].Name = "Entry"
	at := stratplan.Point{X: 10.5, Y: -20, Layer: "default"}
	p.Phases[0] = stratplan.Phase{
		ID: uuid.New(), Name: "Default", Note: "Slow.",
		Moves:   []stratplan.Move{{Slot: 1, Note: "Peek", Path: []stratplan.Point{at, {X: 1, Y: 1, Layer: "lower"}}, View: new(90.0)}},
		Throws:  []stratplan.Throw{{ID: uuid.New(), Slot: 1, GrenadeType: "he", From: at, To: at, LineupID: uuid.NullUUID{UUID: lineup, Valid: true}}, {ID: uuid.New(), Slot: 2, GrenadeType: "flash", From: at, To: at}},
		Enemies: []stratplan.Enemy{{ID: uuid.New(), Position: at, Text: "AWP"}},
		Bomb:    stratplan.Bomb{Carrier: new(2), Planted: &at},
	}
	return p
}

func TestCreate(t *testing.T) {
	svc, _, _ := fixture(t)
	in := input("nuke", dbgen.TeamSideT, "  Ramp rush ")
	in.Description = "Fast."

	got := mustCreate(t, svc, alice, in)

	if got.Map != "nuke" || got.Side != dbgen.TeamSideT || got.Name != "Ramp rush" || got.Description != "Fast." || got.Version != 1 ||
		got.PhaseCount != 1 || got.Owner != "" || !got.Editable || got.CopiedFrom != "" || got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Errorf("Create() = %+v", got)
	}
	read, plan, err := svc.Get(ctx, member(alice), got.ID)
	if err != nil || read != got || len(plan.Players) != 5 || len(plan.Phases) != 1 {
		t.Errorf("Get() = %+v, %+v, %v", read, plan, err)
	}
}

func TestCreateWithAPlan(t *testing.T) {
	svc, lineupSvc, _ := fixture(t)
	lineup := mustLineup(t, lineupSvc, bobby, "nuke")

	strat, err := svc.Create(ctx, alice, input("nuke", "t", "Round 3"), planWith(lineup))
	if err != nil {
		t.Fatal(err)
	}
	_, plan, err := svc.Get(ctx, member(alice), strat.ID)
	if err != nil || plan.Players[0].Name != "Entry" || len(plan.Phases[0].Moves[0].Path) != 2 || plan.Phases[0].Throws[0].LineupTitle != "Vent smoke" {
		t.Errorf("Get() = %+v, %v, want the plan with its lineup", plan, err)
	}

	broken := planWith(lineup)
	broken.Phases[0].Moves[0].Path[0].Layer = "attic"
	for want, tc := range map[string]struct {
		mapSlug string
		plan    stratplan.Plan
	}{
		"on another map": {"mirage", planWith(lineup)},
		"no layer":       {"nuke", broken},
	} {
		if _, err := svc.Create(ctx, alice, input(tc.mapSlug, "t", "x"), tc.plan); !errors.Is(err, strats.ErrInvalidInput) || !strings.Contains(err.Error(), want) {
			t.Errorf("Create() = %v, want ErrInvalidInput containing %q", err, want)
		}
	}
	if list, err := svc.List(ctx, member(alice), strats.Filter{}); err != nil || len(list) != 1 {
		t.Errorf("List() = %+v, %v, want only the valid strat", list, err)
	}
}

func TestInvalidInput(t *testing.T) {
	svc, _, _ := fixture(t)
	long := input("nuke", "t", "x")
	long.Description = strings.Repeat("ä", 4001)
	broken := input("nuke", "t", "x")
	broken.Description = "\x00"
	for want, in := range map[string]strats.New{
		"name must not be empty":        input("nuke", "t", " "),
		"at most 120 characters":        input("nuke", "t", strings.Repeat("ä", 121)),
		"at most 4000 characters":       long,
		"must be valid text":            broken,
		`unknown side "x"`:              input("nuke", "x", "x"),
		"the map is not valid text":     input("\x00", "t", "x"),
		`unknown map "atlantis"`:        input("atlantis", "t", "x"),
		"name and the description must": input("nuke", "t", "\xff"),
	} {
		if _, err := svc.Create(ctx, alice, in, stratplan.New()); !errors.Is(err, strats.ErrInvalidInput) || !strings.Contains(err.Error(), want) {
			t.Errorf("Create() = %v, want ErrInvalidInput containing %q", err, want)
		}
	}
	for want, filter := range map[string]strats.Filter{"unknown side": {Side: "x"}, "map is not valid text": {Map: "\x00"}} {
		if _, err := svc.List(ctx, member(alice), filter); !errors.Is(err, strats.ErrInvalidInput) || !strings.Contains(err.Error(), want) {
			t.Errorf("List() = %v, want ErrInvalidInput containing %q", err, want)
		}
	}
}

func TestList(t *testing.T) {
	svc, _, _ := fixture(t)
	a := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	b := mustCreate(t, svc, bobby, input("nuke", "ct", "B"))
	c := mustCreate(t, svc, alice, input("mirage", "t", "C"))
	b.Owner, b.Editable = "bobby", false // as Alice sees it

	for name, tc := range map[string]struct {
		filter strats.Filter
		want   []strats.Strat
	}{
		"everything":  {strats.Filter{}, []strats.Strat{c, b, a}},
		"map":         {strats.Filter{Map: "nuke"}, []strats.Strat{b, a}},
		"side":        {strats.Filter{Side: "t"}, []strats.Strat{c, a}},
		"both":        {strats.Filter{Map: "nuke", Side: "t"}, []strats.Strat{a}},
		"unknown map": {strats.Filter{Map: "atlantis"}, []strats.Strat{}},
	} {
		if got, err := svc.List(ctx, member(alice), tc.filter); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: List() = %+v, %v, want %+v", name, got, err, tc.want)
		}
	}
}

func TestUpdateStoresThePlan(t *testing.T) {
	svc, lineupSvc, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	lineup := mustLineup(t, lineupSvc, bobby, "nuke")
	in := strats.Update{Version: 1, Text: strats.Text{Name: " B ", Description: "New"}, Plan: planWith(lineup)}

	got, plan, err := svc.Update(ctx, member(alice), strat.ID, in)
	if err != nil || got.Name != "B" || got.Description != "New" || got.Version != 2 || got.Map != "nuke" || !got.UpdatedAt.After(strat.UpdatedAt) {
		t.Fatalf("Update() = %+v, %v", got, err)
	}
	want := planWith(lineup)
	want.Phases[0].ID = in.Plan.Phases[0].ID
	for i := range want.Phases[0].Throws {
		want.Phases[0].Throws[i].ID = in.Plan.Phases[0].Throws[i].ID
	}
	want.Phases[0].Enemies[0].ID = in.Plan.Phases[0].Enemies[0].ID
	// The lineup decides what is thrown and where.
	throw := &want.Phases[0].Throws[0]
	throw.GrenadeType, throw.LineupTitle = "smoke", "Vent smoke"
	throw.From, throw.To = stratplan.Point{X: 1, Y: 2, Layer: "default"}, stratplan.Point{X: 3, Y: 4, Layer: "lower"}
	if !reflect.DeepEqual(plan, want) {
		t.Errorf("plan = %+v\nwant   %+v", plan, want)
	}

	// Everybody reads the same, also after the lineup changed.
	changed := lineupInput("nuke")
	changed.Title, changed.GrenadeType, changed.Throw.X = "Better smoke", "molotov", 100
	if _, err := lineupSvc.Update(ctx, member(bobby), lineup, changed); err != nil {
		t.Fatal(err)
	}
	throw.LineupTitle, throw.GrenadeType, throw.From.X = "Better smoke", "molotov", 100
	seen, plan, err := svc.Get(ctx, member(bobby), strat.ID)
	if err != nil || seen.Owner != "alice" || seen.Editable || !reflect.DeepEqual(plan, want) {
		t.Errorf("Get() as another user = %+v, %+v, %v", seen, plan, err)
	}
}

func TestTheMapOfALineupInAStratStays(t *testing.T) {
	svc, lineupSvc, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	lineup := mustLineup(t, lineupSvc, alice, "nuke")
	if _, _, err := svc.Update(ctx, member(alice), strat.ID, strats.Update{Version: 1, Text: strat.Text, Plan: planWith(lineup)}); err != nil {
		t.Fatal(err)
	}
	if _, err := lineupSvc.Update(ctx, member(alice), lineup, lineupInput("mirage")); !errors.Is(err, lineups.ErrInStrat) {
		t.Errorf("moving the lineup to another map = %v, want ErrInStrat", err)
	}

	// Without the lineup in the plan, it is free again.
	if _, _, err := svc.Update(ctx, member(alice), strat.ID, strats.Update{Version: 2, Text: strat.Text, Plan: stratplan.New()}); err != nil {
		t.Fatal(err)
	}
	if _, err := lineupSvc.Update(ctx, member(alice), lineup, lineupInput("mirage")); err != nil {
		t.Errorf("moving the lineup after it left the strat = %v", err)
	}
	_, _, err := svc.Update(ctx, member(alice), strat.ID, strats.Update{Version: 3, Text: strat.Text, Plan: planWith(lineup)})
	if !errors.Is(err, strats.ErrInvalidInput) || !strings.Contains(err.Error(), "another map") {
		t.Errorf("using a lineup of another map = %v, want ErrInvalidInput", err)
	}
}

func TestADeletedLineupLeavesItsThrow(t *testing.T) {
	svc, lineupSvc, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	lineup := mustLineup(t, lineupSvc, alice, "nuke")
	in := strats.Update{Version: 1, Text: strat.Text, Plan: planWith(lineup)}
	if _, _, err := svc.Update(ctx, member(alice), strat.ID, in); err != nil {
		t.Fatal(err)
	}
	if err := lineupSvc.Delete(ctx, member(alice), lineup); err != nil {
		t.Fatal(err)
	}

	check := func(plan stratplan.Plan, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if got := plan.Phases[0].Throws[0]; got.LineupID.Valid || got.LineupTitle != "" || got.GrenadeType != "smoke" || got.From.X != 1 || got.To.Layer != "lower" {
			t.Errorf("throw = %+v, want what the lineup was", got)
		}
	}
	_, plan, err := svc.Get(ctx, member(alice), strat.ID)
	check(plan, err)

	// An editor that is still open does not know about it and can save anyway.
	in.Version = 2
	in.Plan.Phases[0].Throws[0].LineupID = uuid.NullUUID{UUID: lineup, Valid: true}
	_, plan, err = svc.Update(ctx, member(alice), strat.ID, in)
	check(plan, err)
}

func TestRefusedUpdatesChangeNothing(t *testing.T) {
	svc, _, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	valid := strats.Update{Version: 1, Text: strats.Text{Name: "B"}, Plan: stratplan.New()}
	noName, noPhases, old := valid, valid, valid
	noName.Name = ""
	noPhases.Plan = stratplan.Plan{}
	old.Version = 0

	for name, tc := range map[string]struct {
		user, id uuid.UUID
		in       strats.Update
		want     error
	}{
		"somebody else":  {bobby, strat.ID, valid, strats.ErrForbidden},
		"unknown strat":  {alice, uuid.New(), valid, strats.ErrNotFound},
		"no name":        {alice, strat.ID, noName, strats.ErrInvalidInput},
		"invalid plan":   {alice, strat.ID, noPhases, strats.ErrInvalidInput},
		"an old version": {alice, strat.ID, old, strats.ErrOutdated},
	} {
		if _, _, err := svc.Update(ctx, member(tc.user), tc.id, tc.in); !errors.Is(err, tc.want) {
			t.Errorf("%s: Update() = %v, want %v", name, err, tc.want)
		}
	}
	if got, _, err := svc.Get(ctx, member(alice), strat.ID); err != nil || got != strat {
		t.Errorf("Get() = %+v, %v, want it unchanged", got, err)
	}
}

func TestDelete(t *testing.T) {
	svc, _, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	if err := svc.Delete(ctx, member(bobby), strat.ID); !errors.Is(err, strats.ErrForbidden) {
		t.Errorf("Delete() by somebody else = %v, want ErrForbidden", err)
	}
	if err := svc.Delete(ctx, member(alice), strat.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Get(ctx, member(alice), strat.ID); !errors.Is(err, strats.ErrNotFound) {
		t.Errorf("Get() after deleting = %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctx, member(alice), strat.ID); !errors.Is(err, strats.ErrNotFound) {
		t.Errorf("deleting it again = %v, want ErrNotFound", err)
	}
}

func TestCopy(t *testing.T) {
	svc, lineupSvc, _ := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "ct", "A"))
	lineup := mustLineup(t, lineupSvc, alice, "nuke")
	if _, _, err := svc.Update(ctx, member(alice), strat.ID, strats.Update{Version: 1, Text: strat.Text, Plan: planWith(lineup)}); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Copy(ctx, bobby, strat.ID)
	if err != nil || got.ID == strat.ID || !got.Editable || got.Owner != "" || got.CopiedFrom != "alice" || got.Version != 1 || got.Name != "A" || got.Side != "ct" {
		t.Fatalf("Copy() = %+v, %v", got, err)
	}
	if err := svc.Delete(ctx, member(alice), strat.ID); err != nil {
		t.Fatal(err)
	}
	_, plan, err := svc.Get(ctx, member(bobby), got.ID)
	if err != nil || len(plan.Phases) != 1 || plan.Phases[0].Throws[0].LineupTitle != "Vent smoke" {
		t.Errorf("the copy after its source is deleted = %+v, %v", plan, err)
	}
	if _, err := svc.Copy(ctx, bobby, strat.ID); !errors.Is(err, strats.ErrNotFound) {
		t.Errorf("copying an unknown strat = %v, want ErrNotFound", err)
	}
}

func TestADatabaseFailureIsReported(t *testing.T) {
	svc, lineupSvc, pool := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", "t", "A"))
	lineup := mustLineup(t, lineupSvc, alice, "nuke")

	sweep := func(name string, op func(*strats.Service) error) {
		t.Run(name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return op(strats.NewService(db)) })
		})
	}
	sweep("create", func(s *strats.Service) error {
		_, err := s.Create(ctx, alice, input("nuke", "t", "B"), planWith(lineup))
		return err
	})
	sweep("list", func(s *strats.Service) error { _, err := s.List(ctx, member(alice), strats.Filter{}); return err })
	sweep("get", func(s *strats.Service) error { _, _, err := s.Get(ctx, member(alice), strat.ID); return err })
	sweep("update", func(s *strats.Service) error {
		_, _, err := s.Update(ctx, member(alice), strat.ID, strats.Update{Version: 1, Text: strat.Text, Plan: planWith(lineup)})
		return err
	})
	sweep("copy", func(s *strats.Service) error { _, err := s.Copy(ctx, bobby, strat.ID); return err })
	sweep("delete", func(s *strats.Service) error { return s.Delete(ctx, member(alice), strat.ID) })
}

func TestAdminsChangeTheStratsOfOthers(t *testing.T) {
	svc, _, _ := fixture(t)
	admin := access.User{ID: bobby, Admin: true}
	strat := mustCreate(t, svc, alice, input("nuke", dbgen.TeamSideT, "Ramp"))

	seen, plan, err := svc.Get(ctx, admin, strat.ID)
	if err != nil || !seen.Editable || seen.Owner != "alice" {
		t.Fatalf("Get() = %+v, %v, want an editable strat of alice", seen, err)
	}
	changed, _, err := svc.Update(ctx, admin, strat.ID, strats.Update{Version: 1, Text: strats.Text{Name: "Outside"}, Plan: plan})
	if err != nil || changed.Name != "Outside" || changed.Owner != "alice" {
		t.Errorf("Update() = %+v, %v, want the changed strat of alice", changed, err)
	}
	if err := svc.Delete(ctx, admin, strat.ID); err != nil {
		t.Errorf("Delete() = %v", err)
	}
}

func TestStratsOnAnInactiveMapAreHidden(t *testing.T) {
	svc, _, pool := fixture(t)
	strat := mustCreate(t, svc, alice, input("nuke", dbgen.TeamSideT, "Ramp"))
	if _, err := pool.Exec(ctx, `UPDATE maps SET active = false WHERE slug = 'nuke'`); err != nil {
		t.Fatal(err)
	}

	if list, err := svc.List(ctx, member(alice), strats.Filter{}); err != nil || len(list) != 0 {
		t.Errorf("List() = %+v, %v, want none", list, err)
	}
	if _, _, err := svc.Get(ctx, member(alice), strat.ID); !errors.Is(err, strats.ErrNotFound) {
		t.Errorf("Get() = %v, want ErrNotFound", err)
	}
	if _, err := svc.Copy(ctx, bobby, strat.ID); !errors.Is(err, strats.ErrNotFound) {
		t.Errorf("Copy() = %v, want ErrNotFound", err)
	}
}
