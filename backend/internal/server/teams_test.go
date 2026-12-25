package server_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/teams"
)

const (
	teamBody   = `{"name":"Five Stack"}`
	memberBody = `{"username":"bobby","role":"editor"}`
	roleBody   = `{"role":"viewer"}`
)

var (
	teamID     = uuid.MustParse("88888888-8888-8888-8888-888888888888")
	memberID   = uuid.MustParse("99999999-9999-9999-9999-999999999999")
	teamPath   = "/teams/" + teamID.String()
	memberPath = teamPath + "/members/" + memberID.String()

	testTeam   = teams.Team{ID: teamID, Name: "Five Stack", Role: dbgen.TeamRoleOwner, Members: 2, CreatedAt: lineupMadeAt}
	testMember = teams.Member{ID: memberID, Username: "bobby", Role: dbgen.TeamRoleEditor}

	teamJSON   = `{"createdAt":"2031-02-03T04:05:06Z","id":"` + teamID.String() + `","memberCount":2,"name":"Five Stack","role":"owner"}`
	memberJSON = `{"role":"editor","userId":"` + memberID.String() + `","username":"bobby"}`
)

// fakeTeams answers with a fixed team and records what it was asked.
type fakeTeams struct {
	err error

	user, id, member uuid.UUID
	name             string
	role             dbgen.TeamRole
}

func (f *fakeTeams) Create(_ context.Context, user uuid.UUID, name string) (teams.Team, error) {
	f.user, f.name = user, name
	return testTeam, f.err
}

func (f *fakeTeams) List(_ context.Context, user uuid.UUID) ([]teams.Team, error) {
	f.user = user
	return []teams.Team{testTeam}, f.err
}

func (f *fakeTeams) Get(_ context.Context, user, id uuid.UUID) (teams.Team, []teams.Member, error) {
	f.user, f.id = user, id
	return testTeam, []teams.Member{testMember}, f.err
}

func (f *fakeTeams) Rename(_ context.Context, user, id uuid.UUID, name string) error {
	f.user, f.id, f.name = user, id, name
	return f.err
}

func (f *fakeTeams) Delete(_ context.Context, user, id uuid.UUID) error {
	f.user, f.id = user, id
	return f.err
}

func (f *fakeTeams) AddMember(_ context.Context, user, id uuid.UUID, username string, role dbgen.TeamRole) (teams.Member, error) {
	f.user, f.id, f.name, f.role = user, id, username, role
	return testMember, f.err
}

func (f *fakeTeams) SetRole(_ context.Context, user, id, member uuid.UUID, role dbgen.TeamRole) error {
	f.user, f.id, f.member, f.role = user, id, member, role
	return f.err
}

func (f *fakeTeams) RemoveMember(_ context.Context, user, id, member uuid.UUID) error {
	f.user, f.id, f.member = user, id, member
	return f.err
}

func newTeamServer(f *fakeTeams, a *fakeAuth) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, f, server.Options{})
}

// teamEndpoints are the operations with their answer and what the service is asked.
var teamEndpoints = []struct {
	endpoint
	status int
	answer string
	asked  fakeTeams
}{
	{endpoint{"list", http.MethodGet, "/teams", ""}, 200, "[" + teamJSON + "]", fakeTeams{user: testUser.ID}},
	{endpoint{"create", http.MethodPost, "/teams", teamBody}, 201, teamJSON, fakeTeams{user: testUser.ID, name: "Five Stack"}},
	{endpoint{"get", http.MethodGet, teamPath, ""}, 200, `{"members":[` + memberJSON + `],"team":` + teamJSON + `}`, fakeTeams{user: testUser.ID, id: teamID}},
	{endpoint{"rename", http.MethodPut, teamPath, teamBody}, 204, "", fakeTeams{user: testUser.ID, id: teamID, name: "Five Stack"}},
	{endpoint{"delete", http.MethodDelete, teamPath, ""}, 204, "", fakeTeams{user: testUser.ID, id: teamID}},
	{endpoint{"add member", http.MethodPost, teamPath + "/members", memberBody}, 201, memberJSON, fakeTeams{user: testUser.ID, id: teamID, name: "bobby", role: dbgen.TeamRoleEditor}},
	{endpoint{"set role", http.MethodPut, memberPath, roleBody}, 204, "", fakeTeams{user: testUser.ID, id: teamID, member: memberID, role: dbgen.TeamRoleViewer}},
	{endpoint{"remove member", http.MethodDelete, memberPath, ""}, 204, "", fakeTeams{user: testUser.ID, id: teamID, member: memberID}},
}

func TestTeamEndpoints(t *testing.T) {
	for _, e := range teamEndpoints {
		f := &fakeTeams{}
		rec := send(newTeamServer(f, &fakeAuth{}), e.method, e.path, e.body, true)
		if rec.Code != e.status || strings.TrimSpace(rec.Body.String()) != e.answer {
			t.Errorf("%s = %d %s, want %d %s", e.name, rec.Code, rec.Body, e.status, e.answer)
		}
		if *f != e.asked {
			t.Errorf("%s: the service got %+v, want %+v", e.name, *f, e.asked)
		}

		for name, tc := range map[string]struct {
			auth   fakeAuth
			err    error
			status int
			code   string
		}{
			"unknown session":    {fakeAuth{authenticateErr: auth.ErrUnauthenticated}, nil, 401, "unauthenticated"},
			"the check fails":    {fakeAuth{authenticateErr: errors.New("boom")}, nil, 500, "internal_error"},
			"the service breaks": {fakeAuth{}, errors.New("boom"), 500, "internal_error"},
		} {
			f := &fakeTeams{err: tc.err}
			rec := send(newTeamServer(f, &tc.auth), e.method, e.path, e.body, true)
			if rec.Code != tc.status || errorCode(t, rec) != tc.code {
				t.Errorf("%s, %s = %d %s, want %d %s", e.name, name, rec.Code, rec.Body, tc.status, tc.code)
			}
			if tc.err == nil && f.user != uuid.Nil {
				t.Errorf("%s, %s: the service was called without a user", e.name, name)
			}
		}
	}
}

func TestRefusedChangesOfATeam(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{teams.ErrInvalidInput, 400, "invalid_input"},
		{teams.ErrForbidden, 403, "forbidden"},
		{teams.ErrNotFound, 404, "not_found"},
		{teams.ErrUnknownUser, 404, "unknown_user"},
		{teams.ErrAlreadyMember, 409, "already_member"},
		{teams.ErrFull, 409, "too_many_members"},
	} {
		rec := send(newTeamServer(&fakeTeams{err: tc.err}, &fakeAuth{}), http.MethodPost, teamPath+"/members", memberBody, true)
		if rec.Code != tc.status || errorCode(t, rec) != tc.code {
			t.Errorf("%v = %d %s, want %d %s", tc.err, rec.Code, rec.Body, tc.status, tc.code)
		}
	}
}
