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
	done := strings.NewReplacer(`"problem":"damaged",`, "", `"failed"`, `"done","throws":0`, `"received"`, `"map":"nuke","received"`).Replace(demoJSON)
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
