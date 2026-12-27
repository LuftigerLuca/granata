package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

const demoBody = `{"fileName":"match.dem","size":100}`

var (
	demoID     = uuid.MustParse("77777777-7777-7777-7777-777777777777")
	demoPath   = "/demos/" + demoID.String()
	partPath   = demoPath + "/parts?offset=40"
	throwsPath = demoPath + "/throws"
	roundsPath = demoPath + "/rounds"

	testDemo = demos.Import{
		ID: demoID, FileName: "match.dem", Size: 100, Received: 40, Status: dbgen.DemoStatusFailed,
		Problem: dbgen.DemoProblemDamaged, CreatedAt: time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC),
	}
	demoJSON = `{"createdAt":"2031-02-03T04:05:06Z","fileName":"match.dem","id":"` + demoID.String() + `","problem":"damaged","received":40,"size":100,"status":"failed"}`
)

// fakeDemos answers with a fixed demo and records what it was asked.
type fakeDemos struct {
	err error

	owner, id    uuid.UUID
	fileName     string
	size, offset int64
	number       int32
	data         string
}

func (f *fakeDemos) Create(_ context.Context, owner uuid.UUID, fileName string, size int64) (demos.Import, error) {
	f.owner, f.fileName, f.size = owner, fileName, size
	return testDemo, f.err
}

func (f *fakeDemos) List(_ context.Context, owner uuid.UUID) ([]demos.Import, error) {
	f.owner = owner
	done := testDemo
	done.Status, done.Problem, done.Map = dbgen.DemoStatusDone, "", "nuke" // without any throws
	done.Rounds = new(0)
	return []demos.Import{testDemo, done}, f.err
}

func (f *fakeDemos) Get(_ context.Context, owner, id uuid.UUID) (demos.Import, error) {
	f.owner, f.id = owner, id
	return testDemo, f.err
}

func (f *fakeDemos) Throws(_ context.Context, owner, id uuid.UUID) ([]demos.Throw, error) {
	f.owner, f.id = owner, id
	return []demos.Throw{{
		ID: lineupID, ThrowLayer: "default", TargetLayer: "lower",
		Throw: demofile.Throw{
			Round: 3, Tick: 4000, Player: "s1mple",
			GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT,
			Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthBothClicks,
			Position: demofile.Position{X: 1.5, Y: -2}, Target: demofile.Position{X: 4, Y: 5, Z: -600},
			Pitch: -12.5, Yaw: 90,
		},
		Match: &demos.Match{LineupID: demoID, Title: "Window", Distance: 200.5, OtherLevel: true},
	}}, f.err
}

func (f *fakeDemos) Rounds(_ context.Context, owner, id uuid.UUID) ([]demos.Round, error) {
	f.owner, f.id = owner, id
	return []demos.Round{{Number: 1, Duration: 40.5}, {Number: 2, Duration: 90, Planted: new(60.25)}}, f.err
}

func (f *fakeDemos) Round(_ context.Context, owner, id uuid.UUID, number int32) (demos.RoundDetails, error) {
	f.owner, f.id, f.number = owner, id, number
	at := demos.RoundPosition{X: 1, Y: -2, Layer: "lower"}
	return demos.RoundDetails{
		Round: demos.Round{Number: 2, Duration: 90, Planted: new(60.25)}, PlantedAt: &at,
		Players: []demos.RoundPlayer{
			{
				ID: 7, Name: "s1mple", Side: dbgen.TeamSideT, Died: new(70.5), Carried: []demos.RoundSpan{{From: 0, To: 60.25}},
				Path: []demos.RoundPoint{{Time: 0.5, RoundPosition: at, Yaw: 90}},
			},
			{ID: 8, Name: "ropz", Side: dbgen.TeamSideCt},
		},
		Throws: []demos.RoundThrow{{PlayerID: 7, Time: 3, GrenadeType: dbgen.GrenadeTypeSmoke, From: at, To: at, Match: &demos.Match{LineupID: demoID, Title: "Window", Distance: 20, Hit: true}}, {PlayerID: 8, Time: 4, GrenadeType: dbgen.GrenadeTypeFlash, From: at, To: at}},
	}, f.err
}

func (f *fakeDemos) AddPart(_ context.Context, owner, id uuid.UUID, offset int64, data []byte) (demos.Import, error) {
	f.owner, f.id, f.offset, f.data = owner, id, offset, string(data)
	return testDemo, f.err
}

func (f *fakeDemos) Delete(_ context.Context, owner, id uuid.UUID) error {
	f.owner, f.id = owner, id
	return f.err
}

func newDemoServer(f *fakeDemos, a *fakeAuth) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, &fakeLineups{}, f, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
}

var demoEndpoints = []endpoint{
	{"list", http.MethodGet, "/demos", ""},
	{"create", http.MethodPost, "/demos", demoBody},
	{"get", http.MethodGet, demoPath, ""},
	{"add part", http.MethodPut, partPath, "part"},
	{"delete", http.MethodDelete, demoPath, ""},
	{"list throws", http.MethodGet, throwsPath, ""},
	{"list rounds", http.MethodGet, roundsPath, ""},
	{"get a round", http.MethodGet, roundsPath + "/2", ""},
}

func TestDemoEndpointsNeedASession(t *testing.T) {
	for _, e := range demoEndpoints {
		for name, tc := range map[string]struct {
			auth   *fakeAuth
			status int
		}{
			"unknown session": {&fakeAuth{authenticateErr: auth.ErrUnauthenticated}, http.StatusUnauthorized},
			"the check fails": {&fakeAuth{authenticateErr: errors.New("boom")}, http.StatusInternalServerError},
		} {
			f := &fakeDemos{}
			if rec := send(newDemoServer(f, tc.auth), e.method, e.path, e.body, true); rec.Code != tc.status {
				t.Errorf("%s, %s: status = %d, want %d", e.name, name, rec.Code, tc.status)
			}
			if f.owner != uuid.Nil {
				t.Errorf("%s, %s: the service was called without a user", e.name, name)
			}
		}
	}
}

func TestDemoEndpointsReportUnexpectedFailures(t *testing.T) {
	for _, e := range demoEndpoints {
		rec := send(newDemoServer(&fakeDemos{err: errors.New("boom")}, &fakeAuth{}), e.method, e.path, e.body, true)
		if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal_error" {
			t.Errorf("%s = %d %s, want 500 internal_error", e.name, rec.Code, rec.Body)
		}
	}
}

func TestDemoEndpoints(t *testing.T) {
	done := strings.NewReplacer(`"problem":"damaged",`, "", `"failed"`, `"done","throws":0`, `"size"`, `"rounds":0,"size"`, `"received"`, `"map":"nuke","received"`).Replace(demoJSON)
	for name, tc := range map[string]struct {
		endpoint endpoint
		status   int
		body     string
		want     fakeDemos
	}{
		"list":     {demoEndpoints[0], http.StatusOK, "[" + demoJSON + "," + done + "]", fakeDemos{owner: testUser.ID}},
		"create":   {demoEndpoints[1], http.StatusCreated, demoJSON, fakeDemos{owner: testUser.ID, fileName: "match.dem", size: 100}},
		"get":      {demoEndpoints[2], http.StatusOK, demoJSON, fakeDemos{owner: testUser.ID, id: demoID}},
		"add part": {demoEndpoints[3], http.StatusOK, demoJSON, fakeDemos{owner: testUser.ID, id: demoID, offset: 40, data: "part"}},
		"delete":   {demoEndpoints[4], http.StatusNoContent, "", fakeDemos{owner: testUser.ID, id: demoID}},
		"list throws": {demoEndpoints[5], http.StatusOK, `[{"grenadeType":"smoke","id":"` + lineupID.String() + `","match":{"distance":200.5,"hit":false,"lineupId":"` + demoID.String() + `","otherLevel":true,"title":"Window"},"pitch":-12.5,"player":"s1mple","round":3,"side":"t","strength":"both_clicks",` +
			`"target":{"x":4,"y":5,"z":-600},"targetLayer":"lower","technique":"jump","throw":{"x":1.5,"y":-2,"z":0},"throwLayer":"default","yaw":90}]`, fakeDemos{owner: testUser.ID, id: demoID}},
		"list rounds": {demoEndpoints[6], http.StatusOK, `[{"duration":40.5,"number":1},{"duration":90,"number":2,"planted":60.25}]`, fakeDemos{owner: testUser.ID, id: demoID}},
		"get a round": {demoEndpoints[7], http.StatusOK, `{"plantedAt":{"layer":"lower","x":1,"y":-2},` +
			`"players":[{"carried":[{"from":0,"to":60.25}],"died":70.5,"id":7,"name":"s1mple","path":[{"at":{"layer":"lower","x":1,"y":-2},"time":0.5,"yaw":90}],"side":"t"},` +
			`{"carried":[],"id":8,"name":"ropz","path":[],"side":"ct"}],"round":{"duration":90,"number":2,"planted":60.25},` +
			`"throws":[{"from":{"layer":"lower","x":1,"y":-2},"grenadeType":"smoke","match":{"distance":20,"hit":true,"lineupId":"` + demoID.String() + `","otherLevel":false,"title":"Window"},"playerId":7,"time":3,"to":{"layer":"lower","x":1,"y":-2}},` +
			`{"from":{"layer":"lower","x":1,"y":-2},"grenadeType":"flash","playerId":8,"time":4,"to":{"layer":"lower","x":1,"y":-2}}]}`, fakeDemos{owner: testUser.ID, id: demoID, number: 2}},
	} {
		f := &fakeDemos{}
		rec := send(newDemoServer(f, &fakeAuth{}), tc.endpoint.method, tc.endpoint.path, tc.endpoint.body, true)
		if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.body {
			t.Errorf("%s = %d %s, want %d %s", name, rec.Code, rec.Body, tc.status, tc.body)
		}
		if *f != tc.want {
			t.Errorf("%s: the service got %+v, want %+v", name, *f, tc.want)
		}
	}
}

func TestAPartThatBreaksOffIsNotStored(t *testing.T) {
	f := &fakeDemos{}
	req := httptest.NewRequest(http.MethodPut, partPath, iotest.ErrReader(errors.New("connection lost")))
	req.AddCookie(&http.Cookie{Name: "granata_session", Value: "session-token"}) //nolint:gosec // a request cookie carries no attributes
	rec := httptest.NewRecorder()
	newDemoServer(f, &fakeAuth{}).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError || f.owner != uuid.Nil {
		t.Errorf("status = %d, the service got %+v, want 500 and no call", rec.Code, *f)
	}
}
