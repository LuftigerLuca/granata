package lineups_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
	"github.com/LuftigerLuca/granata/backend/internal/teams"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

var carol = uuid.MustParse("00000000-0000-0000-0000-0000000000c3")

// teamFixture is a set of Alice in her team. Bobby can edit and added a lineup with a
// screenshot, Carol is not in the team.
type teamFixture struct {
	svc    *lineups.Service
	teams  *teams.Service
	pool   *pgxpool.Pool
	team   uuid.UUID
	set    uuid.UUID
	hers   lineups.Lineup // Alice's lineup in the set
	his    lineups.Lineup // Bobby's lineup in the set
	secret lineups.Lineup // Bobby's lineup that is in no set
	media  uuid.UUID      // the screenshot of his
}

func newTeamFixture(t *testing.T) teamFixture {
	t.Helper()
	ctx := context.Background()
	svc, pool := fixture(t)
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, username, password_hash) VALUES ($1, 'carol', 'hash')`, carol); err != nil {
		t.Fatal(err)
	}
	f := teamFixture{svc: svc, teams: teams.NewService(pool), pool: pool, set: mustCreateSet(t, svc, alice, "Execute").ID}
	team, err := f.teams.Create(ctx, alice, "Five Stack")
	if err != nil {
		t.Fatal(err)
	}
	f.team = team.ID
	in := valid()
	in.Title = "Hers"
	f.hers = mustCreate(t, svc, alice, in)
	in.Title = "His"
	f.his = mustCreate(t, svc, bobby, in)
	in.Title = "Secret"
	f.secret = mustCreate(t, svc, bobby, in)
	media, mediaErr := svc.AddMedia(ctx, bobby, f.his.ID, picture)
	f.media = media.ID
	_, memberErr := f.teams.AddMember(ctx, alice, f.team, "bobby", dbgen.TeamRoleEditor)
	if err := errors.Join(
		mediaErr, memberErr,
		svc.AddToSet(ctx, alice, f.set, f.hers.ID),
		svc.ShareSetWithTeam(ctx, alice, f.set, inTeam(f.team)),
		svc.AddToSet(ctx, bobby, f.set, f.his.ID),
	); err != nil {
		t.Fatal(err)
	}
	return f
}

func inTeam(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }

func (f teamFixture) setRole(t *testing.T, role dbgen.TeamRole) {
	t.Helper()
	if err := f.teams.SetRole(context.Background(), alice, f.team, bobby, role); err != nil {
		t.Fatal(err)
	}
}

func TestASetOfATeamAsItsMembersSeeIt(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()
	team := lineups.SetTeam{ID: f.team, Name: "Five Stack"}

	for name, tc := range map[string]struct {
		viewer              uuid.UUID
		setOwner, hers, his string // the names of the owners
	}{
		"the owner": {alice, "", "", "bobby"},
		"a member":  {bobby, "alice", "alice", ""},
	} {
		set, list, err := f.svc.GetSet(ctx, tc.viewer, f.set)
		if err != nil || set.Owner != tc.setOwner || set.Team != team || !set.Editable || set.LineupCount != 2 {
			t.Errorf("%s: set = %+v, %v", name, set, err)
		}
		if len(list) != 2 || list[0].Owner != tc.hers || list[1].Owner != tc.his {
			t.Errorf("%s: lineups = %+v", name, list)
		}
		if sets, err := f.svc.ListSets(ctx, tc.viewer); err != nil || len(sets) != 1 || sets[0] != set {
			t.Errorf("%s: ListSets() = %+v, %v, want %+v", name, sets, err, set)
		}
	}

	f.setRole(t, dbgen.TeamRoleViewer)
	if set, _, err := f.svc.GetSet(ctx, bobby, f.set); err != nil || set.Editable {
		t.Errorf("for a viewer: set = %+v, %v, want it not editable", set, err)
	}
	if sets, err := f.svc.ListSets(ctx, carol); err != nil || len(sets) != 0 {
		t.Errorf("ListSets() of a stranger = %+v, %v", sets, err)
	}
}

func TestWhoCanChangeASetOfATeam(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()
	order := []uuid.UUID{f.his.ID, f.hers.ID}
	edit := map[string]func(user uuid.UUID) error{
		"update": func(u uuid.UUID) error {
			_, err := f.svc.UpdateSet(ctx, u, f.set, lineups.SetInput{Name: "B"})
			return err
		},
		"sort": func(u uuid.UUID) error { return f.svc.SortSet(ctx, u, f.set, order) },
		"add":  func(u uuid.UUID) error { return f.svc.AddToSet(ctx, u, f.set, f.his.ID) },
		"remove": func(u uuid.UUID) error {
			return errors.Join(f.svc.RemoveFromSet(ctx, u, f.set, f.hers.ID), f.svc.AddToSet(ctx, alice, f.set, f.hers.ID))
		},
	}
	own := map[string]func(user uuid.UUID) error{
		"delete":    func(u uuid.UUID) error { return f.svc.DeleteSet(ctx, u, f.set) },
		"take back": func(u uuid.UUID) error { return f.svc.ShareSetWithTeam(ctx, u, f.set, uuid.NullUUID{}) },
	}
	check := func(who string, user uuid.UUID, ops map[string]func(uuid.UUID) error, want error) {
		for name, op := range ops {
			if err := op(user); !errors.Is(err, want) {
				t.Errorf("%s: %s = %v, want %v", who, name, err, want)
			}
		}
	}
	check("an editor", bobby, edit, nil)
	check("an editor", bobby, own, lineups.ErrForbidden)
	check("a stranger", carol, edit, lineups.ErrNotFound)
	check("a stranger", carol, own, lineups.ErrNotFound)
	f.setRole(t, dbgen.TeamRoleViewer)
	check("a viewer", bobby, edit, lineups.ErrForbidden)
	check("a viewer", bobby, own, lineups.ErrForbidden)

	// Only somebody's own lineups can be added, even in a team.
	f.setRole(t, dbgen.TeamRoleEditor)
	if err := f.svc.AddToSet(ctx, alice, f.set, f.secret.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("adding the lineup of another member = %v, want ErrNotFound", err)
	}
	if _, err := f.svc.UpdateSet(ctx, bobby, f.set, lineups.SetInput{}); !errors.Is(err, lineups.ErrInvalidInput) {
		t.Errorf("an empty name = %v, want ErrInvalidInput", err)
	}
	// Nobody but the owner can share it by link.
	if _, err := f.svc.ShareSet(ctx, bobby, f.set); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("sharing by link as an editor = %v, want ErrNotFound", err)
	}
}

func TestMembersReadAndPracticeTheLineups(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()

	got, err := f.svc.Get(ctx, alice, f.his.ID)
	if err != nil || got.Owner != "bobby" || got.Progress == nil || got.Progress.Status != dbgen.LearningStatusNew {
		t.Fatalf("Get() = %+v, %v, want Bobby's lineup with Alice's progress", got, err)
	}
	if _, err := f.svc.ReadMedia(ctx, alice, f.his.ID, f.media); err != nil {
		t.Errorf("ReadMedia() = %v", err)
	}
	learning := lineups.ProgressChange{Status: new(dbgen.LearningStatusLearning)}
	due := func(user uuid.UUID) int {
		page, err := f.svc.Due(ctx, user, 10)
		if err != nil {
			t.Fatal(err)
		}
		counted := 0
		counts, err := f.svc.ProgressSummary(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range counts {
			counted += c.Due
		}
		if counted != len(page.Lineups) {
			t.Errorf("the summary counts %d due lineups, but there are %d", counted, len(page.Lineups))
		}
		return counted
	}
	if counts, err := f.svc.ProgressSummary(ctx, alice); err != nil || len(counts) != 1 || counts[0].New != 1 {
		t.Errorf("ProgressSummary() = %+v, %v, want only the own lineup before the other one is started", counts, err)
	}
	if _, err := f.svc.UpdateProgress(ctx, alice, f.his.ID, learning); err != nil {
		t.Fatal(err)
	}
	if hers, his := due(alice), due(bobby); hers != 1 || his != 0 {
		t.Errorf("due = %d for Alice and %d for Bobby, want 1 and 0: progress is private", hers, his)
	}
	if _, err := f.svc.Review(ctx, alice, f.his.ID, srs.Good); err != nil {
		t.Errorf("Review() = %v", err)
	}

	// Reading is all: the lineup still belongs to Bobby.
	_, updateErr := f.svc.Update(ctx, alice, f.his.ID, valid())
	_, mediaErr := f.svc.AddMedia(ctx, alice, f.his.ID, picture)
	_, secretErr := f.svc.Get(ctx, alice, f.secret.ID)
	_, strangerErr := f.svc.Get(ctx, carol, f.his.ID)
	_, strangerMedia := f.svc.ReadMedia(ctx, carol, f.his.ID, f.media)
	_, strangerProgress := f.svc.UpdateProgress(ctx, carol, f.his.ID, learning)
	_, strangerReview := f.svc.Review(ctx, carol, f.his.ID, srs.Good)
	for name, err := range map[string]error{
		"update": updateErr, "add media": mediaErr, "delete": f.svc.Delete(ctx, alice, f.his.ID),
		"delete media":                  f.svc.DeleteMedia(ctx, alice, f.his.ID, f.media),
		"a lineup that is in no set":    secretErr,
		"a stranger reads":              strangerErr,
		"a stranger reads a screenshot": strangerMedia,
		"a stranger learns":             strangerProgress,
		"a stranger reviews":            strangerReview,
	} {
		if !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}
	if n := count(t, f.svc, alice); n != 1 {
		t.Errorf("Alice's library has %d lineups, want only her own", n)
	}

	// Without the set nothing of it is left to practice.
	if err := f.svc.RemoveFromSet(ctx, alice, f.set, f.his.ID); err != nil {
		t.Fatal(err)
	}
	if n := due(alice); n != 0 {
		t.Errorf("%d lineups are due after the lineup left the set, want 0", n)
	}
}

func TestALinkDoesNotShowTheLineupsOfOthers(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()
	token, err := f.svc.ShareSet(ctx, alice, f.set)
	if err != nil {
		t.Fatal(err)
	}

	_, set, list, err := f.svc.SharedSet(ctx, carol, token)
	if err != nil || len(list) != 1 || list[0].ID != f.hers.ID || set.LineupCount != 1 || set.Team != (lineups.SetTeam{}) || set.Editable {
		t.Errorf("SharedSet() = %+v with %+v, %v, want only the lineup of the owner", set, list, err)
	}
	if _, err := f.svc.SharedSetMedia(ctx, token, f.media); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("SharedSetMedia() = %v, want ErrNotFound", err)
	}
	if _, _, err := f.svc.CopySharedSet(ctx, carol, token); err != nil || count(t, f.svc, carol) != 1 {
		t.Errorf("CopySharedSet() = %v, want one copied lineup", err)
	}
}

func TestWhatHappensWhenTheTeamChanges(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change  func(f teamFixture) error
		visible bool // whether Bobby still sees the set
	}{
		"the set is taken back":  {func(f teamFixture) error { return f.svc.ShareSetWithTeam(ctx, alice, f.set, uuid.NullUUID{}) }, false},
		"the member leaves":      {func(f teamFixture) error { return f.teams.RemoveMember(ctx, bobby, f.team, bobby) }, false},
		"the team is deleted":    {func(f teamFixture) error { return f.teams.Delete(ctx, alice, f.team) }, false},
		"it is shared once more": {func(f teamFixture) error { return f.svc.ShareSetWithTeam(ctx, alice, f.set, inTeam(f.team)) }, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newTeamFixture(t)
			if err := tc.change(f); err != nil {
				t.Fatal(err)
			}
			want := []string{"Hers"}
			if tc.visible {
				want = append(want, "His")
			}
			checkSetLineups(t, f.svc, f.set, want...)
			if _, _, err := f.svc.GetSet(ctx, bobby, f.set); (err == nil) != tc.visible {
				t.Errorf("GetSet() by the member = %v, want visible = %v", err, tc.visible)
			}
			if _, err := f.svc.Get(ctx, bobby, f.his.ID); err != nil {
				t.Errorf("the member lost the own lineup: %v", err)
			}
		})
	}
}

func TestTheSetsOfAMemberLeaveWithThem(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()
	set := mustCreateSet(t, f.svc, bobby, "Retake").ID
	if err := errors.Join(
		f.svc.AddToSet(ctx, bobby, set, f.secret.ID),
		f.svc.ShareSetWithTeam(ctx, bobby, set, inTeam(f.team)),
		f.svc.AddToSet(ctx, alice, set, f.hers.ID),
		f.teams.RemoveMember(ctx, alice, f.team, bobby),
	); err != nil {
		t.Fatal(err)
	}
	got, list, err := f.svc.GetSet(ctx, bobby, set)
	if err != nil || got.Team != (lineups.SetTeam{}) || len(list) != 1 || list[0].ID != f.secret.ID {
		t.Errorf("GetSet() = %+v with %+v, %v, want a private set with the own lineup", got, list, err)
	}
	if _, _, err := f.svc.GetSet(ctx, alice, set); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("GetSet() by the team = %v, want ErrNotFound", err)
	}
}

func TestSharingWithATeamNeedsTheRightToEdit(t *testing.T) {
	f := newTeamFixture(t)
	ctx := context.Background()
	set := mustCreateSet(t, f.svc, bobby, "Retake").ID
	f.setRole(t, dbgen.TeamRoleViewer)
	if err := f.svc.ShareSetWithTeam(ctx, bobby, set, inTeam(f.team)); !errors.Is(err, lineups.ErrForbidden) {
		t.Errorf("as a viewer = %v, want ErrForbidden", err)
	}
	strange := mustCreateSet(t, f.svc, carol, "X").ID
	if err := f.svc.ShareSetWithTeam(ctx, carol, strange, inTeam(f.team)); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("with a team of others = %v, want ErrNotFound", err)
	}
}

func TestADatabaseFailureWhenSharingWithATeamIsReported(t *testing.T) {
	f := newTeamFixture(t)
	testutil.SweepDBFaults(t, f.pool, func(db *testutil.FaultDB) error {
		return newService(db, newFakeFiles()).ShareSetWithTeam(context.Background(), alice, f.set, inTeam(f.team))
	})
}
