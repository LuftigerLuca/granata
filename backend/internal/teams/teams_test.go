package teams_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/teams"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

const (
	owner  = dbgen.TeamRoleOwner
	editor = dbgen.TeamRoleEditor
	viewer = dbgen.TeamRoleViewer
)

var (
	alice = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	bobby = uuid.MustParse("00000000-0000-0000-0000-0000000000b2")
	carol = uuid.MustParse("00000000-0000-0000-0000-0000000000c3")

	ctx = context.Background()
)

// fixture is a database with three users and a team of Alice where Bobby is a viewer.
func fixture(t *testing.T) (*teams.Service, *pgxpool.Pool, uuid.UUID) {
	t.Helper()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for id, name := range map[uuid.UUID]string{alice: "alice", bobby: "bobby", carol: "carol"} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, username, password_hash) VALUES ($1, $2, 'hash')`, id, name); err != nil {
			t.Fatal(err)
		}
	}
	svc := teams.NewService(pool)
	team, err := svc.Create(ctx, alice, " Five Stack ")
	if err != nil || team.Name != "Five Stack" || team.Role != owner || team.Members != 1 || team.CreatedAt.IsZero() {
		t.Fatalf("Create() = %+v, %v", team, err)
	}
	if got, err := svc.AddMember(ctx, alice, team.ID, " Bobby ", viewer); err != nil || got != (teams.Member{ID: bobby, Username: "bobby", Role: viewer}) {
		t.Fatalf("AddMember() = %+v, %v", got, err)
	}
	return svc, pool, team.ID
}

func checkMembers(t *testing.T, svc *teams.Service, team uuid.UUID, want ...teams.Member) {
	t.Helper()
	got, members, err := svc.Get(ctx, alice, team)
	if err != nil || !slices.Equal(members, want) || got.Members != len(want) {
		t.Errorf("members = %+v (count %d), %v, want %+v", members, got.Members, err, want)
	}
}

func TestATeamAsItsMembersSeeIt(t *testing.T) {
	svc, _, id := fixture(t)
	if _, err := svc.Create(ctx, bobby, "Aim Club"); err != nil {
		t.Fatal(err)
	}

	list, err := svc.List(ctx, bobby)
	if err != nil || len(list) != 2 || list[0].Name != "Aim Club" || list[0].Role != owner ||
		list[1].ID != id || list[1].Role != viewer || list[1].Members != 2 {
		t.Errorf("List() = %+v, %v, want both teams by name", list, err)
	}
	if list, err := svc.List(ctx, carol); err != nil || len(list) != 0 {
		t.Errorf("List() of somebody without a team = %+v, %v", list, err)
	}
	if team, _, err := svc.Get(ctx, bobby, id); err != nil || team.Role != viewer {
		t.Errorf("Get() = %+v, %v, want the role of the one who asks", team, err)
	}
	checkMembers(t, svc, id, teams.Member{ID: alice, Username: "alice", Role: owner}, teams.Member{ID: bobby, Username: "bobby", Role: viewer})
}

func TestTheOwnerManagesTheTeam(t *testing.T) {
	svc, _, id := fixture(t)
	if _, err := svc.AddMember(ctx, alice, id, "carol", viewer); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		svc.SetRole(ctx, alice, id, carol, editor),
		svc.RemoveMember(ctx, alice, id, bobby),
		svc.Rename(ctx, alice, id, " Six Stack "),
	); err != nil {
		t.Fatal(err)
	}
	checkMembers(t, svc, id, teams.Member{ID: alice, Username: "alice", Role: owner}, teams.Member{ID: carol, Username: "carol", Role: editor})
	if team, _, _ := svc.Get(ctx, alice, id); team.Name != "Six Stack" {
		t.Errorf("name = %q", team.Name)
	}

	if err := svc.Delete(ctx, alice, id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Get(ctx, alice, id); !errors.Is(err, teams.ErrNotFound) {
		t.Errorf("Get() after deleting = %v, want ErrNotFound", err)
	}
}

func TestAMemberCanLeave(t *testing.T) {
	svc, _, id := fixture(t)
	if err := svc.RemoveMember(ctx, bobby, id, bobby); err != nil {
		t.Fatal(err)
	}
	checkMembers(t, svc, id, teams.Member{ID: alice, Username: "alice", Role: owner})
}

func TestWhatIsRefused(t *testing.T) {
	svc, _, id := fixture(t)
	add := func(user, team uuid.UUID, name string, role dbgen.TeamRole) error {
		_, err := svc.AddMember(ctx, user, team, name, role)
		return err
	}
	for name, tc := range map[string]struct{ got, want error }{
		"a member renames":              {svc.Rename(ctx, bobby, id, "X"), teams.ErrForbidden},
		"a member deletes":              {svc.Delete(ctx, bobby, id), teams.ErrForbidden},
		"a member adds":                 {add(bobby, id, "carol", viewer), teams.ErrForbidden},
		"a member gets more rights":     {svc.SetRole(ctx, bobby, id, bobby, editor), teams.ErrForbidden},
		"a member removes the owner":    {svc.RemoveMember(ctx, bobby, id, alice), teams.ErrForbidden},
		"a stranger renames":            {svc.Rename(ctx, carol, id, "X"), teams.ErrNotFound},
		"a stranger deletes":            {svc.Delete(ctx, carol, id), teams.ErrNotFound},
		"a stranger joins":              {add(carol, id, "carol", editor), teams.ErrNotFound},
		"a stranger leaves":             {svc.RemoveMember(ctx, carol, id, carol), teams.ErrNotFound},
		"an unknown team":               {svc.Delete(ctx, alice, uuid.New()), teams.ErrNotFound},
		"the owner leaves":              {svc.RemoveMember(ctx, alice, id, alice), teams.ErrOwner},
		"the owner gets another role":   {svc.SetRole(ctx, alice, id, alice, viewer), teams.ErrOwner},
		"a second owner":                {svc.SetRole(ctx, alice, id, bobby, owner), teams.ErrInvalidInput},
		"adding an owner":               {add(alice, id, "carol", owner), teams.ErrInvalidInput},
		"adding somebody unknown":       {add(alice, id, "nobody", viewer), teams.ErrUnknownUser},
		"adding a name that is no text": {add(alice, id, "a\x00b", viewer), teams.ErrUnknownUser},
		"adding a member again":         {add(alice, id, "bobby", editor), teams.ErrAlreadyMember},
		"adding the owner again":        {add(alice, id, "alice", editor), teams.ErrAlreadyMember},
		"the role of somebody else":     {svc.SetRole(ctx, alice, id, carol, editor), teams.ErrNotFound},
		"removing somebody else":        {svc.RemoveMember(ctx, alice, id, carol), teams.ErrNotFound},
		"renaming to a blank name":      {svc.Rename(ctx, alice, id, " "), teams.ErrInvalidInput},
	} {
		if !errors.Is(tc.got, tc.want) {
			t.Errorf("%s = %v, want %v", name, tc.got, tc.want)
		}
	}
	if _, _, err := svc.Get(ctx, carol, id); !errors.Is(err, teams.ErrNotFound) {
		t.Errorf("Get() by a stranger = %v, want ErrNotFound", err)
	}
	checkMembers(t, svc, id, teams.Member{ID: alice, Username: "alice", Role: owner}, teams.Member{ID: bobby, Username: "bobby", Role: viewer})

	for _, name := range []string{"", " \n", strings.Repeat("ä", 121), "a\x00b", "\xff"} {
		if _, err := svc.Create(ctx, alice, name); !errors.Is(err, teams.ErrInvalidInput) {
			t.Errorf("Create(%q) = %v, want ErrInvalidInput", name, err)
		}
	}
	if _, err := svc.Create(ctx, alice, strings.Repeat("ä", 120)); err != nil {
		t.Errorf("Create() with 120 characters = %v", err)
	}
}

func TestTheNumberOfMembersIsLimited(t *testing.T) {
	svc, pool, id := fixture(t)
	// Two members are there already.
	if _, err := pool.Exec(ctx, `
		WITH more AS (INSERT INTO users (username, password_hash) SELECT 'user_' || n, 'hash' FROM generate_series(3, $2) n RETURNING id)
		INSERT INTO team_members (team_id, user_id, role) SELECT $1, id, 'viewer' FROM more`, id, teams.MaxMembers); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddMember(ctx, alice, id, "carol", viewer); !errors.Is(err, teams.ErrFull) {
		t.Errorf("AddMember() = %v, want ErrFull", err)
	}
	if team, _, err := svc.Get(ctx, alice, id); err != nil || team.Members != teams.MaxMembers {
		t.Errorf("members = %d, %v, want %d", team.Members, err, teams.MaxMembers)
	}
}

func TestADatabaseFailureIsReported(t *testing.T) {
	_, pool, id := fixture(t)
	for _, step := range []struct {
		name string
		op   func(*teams.Service) error
	}{
		{"create", func(s *teams.Service) error { _, err := s.Create(ctx, alice, "X"); return err }},
		{"list", func(s *teams.Service) error { _, err := s.List(ctx, alice); return err }},
		{"get", func(s *teams.Service) error { _, _, err := s.Get(ctx, alice, id); return err }},
		{"rename", func(s *teams.Service) error { return s.Rename(ctx, alice, id, "X") }},
		{"add a member", func(s *teams.Service) error { _, err := s.AddMember(ctx, alice, id, "carol", viewer); return err }},
		{"set a role", func(s *teams.Service) error { return s.SetRole(ctx, alice, id, carol, editor) }},
		{"remove a member", func(s *teams.Service) error { return s.RemoveMember(ctx, alice, id, carol) }},
		{"delete", func(s *teams.Service) error { return s.Delete(ctx, alice, id) }},
	} {
		t.Run(step.name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return step.op(teams.NewService(db)) })
		})
	}
}
