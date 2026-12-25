package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

var (
	lineupID     = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	lineupPath   = "/lineups/" + lineupID.String()
	lineupMadeAt = time.Date(2031, 2, 3, 4, 5, 6, 0, time.UTC)

	testLineup = lineups.Lineup{
		ID:      lineupID,
		OwnerID: testUser.ID,
		Input: lineups.Input{
			Map: "nuke", ThrowLayer: "default", TargetLayer: "lower",
			Title: "Vent smoke", Description: "Jump throw.",
			GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT,
			Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthBothClicks,
			Throw:  lineups.Position{X: 1.5, Y: -2, Z: new(3.0)},
			Target: lineups.Position{X: 4, Y: 5.25, Z: new(-6.0)},
			Pitch:  -12.5, Yaw: 90,
			Tags: []string{"a-site", "retake"},
		},
		CreatedAt: lineupMadeAt,
		UpdatedAt: lineupMadeAt.Add(time.Hour),
	}

	// The JSON that the API accepts for create and replace.
	lineupBody = `{"map":"nuke","throwLayer":"default","targetLayer":"lower","title":"Vent smoke","description":"Jump throw.",
		"grenadeType":"smoke","side":"t","technique":"jump","strength":"both_clicks",
		"throw":{"x":1.5,"y":-2,"z":3},"target":{"x":4,"y":5.25,"z":-6},"pitch":-12.5,"yaw":90,"tags":["a-site","retake"]}`
)

// fakeLineups answers with fixed lineups and records what it was asked.
type fakeLineups struct {
	list []lineups.Lineup
	err  error
	echo bool // Update answers with the input instead of the fixed lineup

	owner uuid.UUID
	id    uuid.UUID
	input lineups.Input
}

func (f *fakeLineups) Create(_ context.Context, owner uuid.UUID, in lineups.Input) (lineups.Lineup, error) {
	f.owner, f.input = owner, in
	return testLineup, f.err
}

func (f *fakeLineups) Update(_ context.Context, owner, id uuid.UUID, in lineups.Input) (lineups.Lineup, error) {
	f.owner, f.id, f.input = owner, id, in
	if f.echo {
		return lineups.Lineup{ID: id, OwnerID: owner, Input: in}, f.err
	}
	return testLineup, f.err
}

func (f *fakeLineups) Get(_ context.Context, owner, id uuid.UUID) (lineups.Lineup, error) {
	f.owner, f.id = owner, id
	return testLineup, f.err
}

func (f *fakeLineups) List(_ context.Context, owner uuid.UUID) ([]lineups.Lineup, error) {
	f.owner = owner
	return f.list, f.err
}

func (f *fakeLineups) Delete(_ context.Context, owner, id uuid.UUID) error {
	f.owner, f.id = owner, id
	return f.err
}

func newLineupServer(f *fakeLineups, a *fakeAuth) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, f, server.Options{})
}

type endpoint struct {
	name, method, path, body string
}

var lineupEndpoints = []endpoint{
	{"list", http.MethodGet, "/lineups", ""},
	{"create", http.MethodPost, "/lineups", lineupBody},
	{"get", http.MethodGet, lineupPath, ""},
	{"update", http.MethodPut, lineupPath, lineupBody},
	{"delete", http.MethodDelete, lineupPath, ""},
}

func TestLineupEndpointsNeedASession(t *testing.T) {
	for _, e := range lineupEndpoints {
		t.Run(e.name, func(t *testing.T) {
			for name, tc := range map[string]struct {
				session bool
				auth    *fakeAuth
				status  int
			}{
				"no cookie":       {false, &fakeAuth{}, http.StatusUnauthorized},
				"unknown session": {true, &fakeAuth{authenticateErr: auth.ErrUnauthenticated}, http.StatusUnauthorized},
				"the check fails": {true, &fakeAuth{authenticateErr: errors.New("boom")}, http.StatusInternalServerError},
			} {
				f := &fakeLineups{}
				rec := send(newLineupServer(f, tc.auth), e.method, e.path, e.body, tc.session)

				if rec.Code != tc.status {
					t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.status)
				}
				if tc.status == http.StatusUnauthorized && errorCode(t, rec) != "unauthenticated" {
					t.Errorf("%s: code = %q, want unauthenticated", name, errorCode(t, rec))
				}
				if f.owner != uuid.Nil {
					t.Errorf("%s: the service was called without a user", name)
				}
			}
		})
	}
}

func TestLineupEndpointsReportUnexpectedFailures(t *testing.T) {
	for _, e := range lineupEndpoints {
		t.Run(e.name, func(t *testing.T) {
			f := &fakeLineups{err: errors.New("boom")}
			rec := send(newLineupServer(f, &fakeAuth{}), e.method, e.path, e.body, true)
			if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal_error" {
				t.Errorf("answer = %d %s, want 500 internal_error", rec.Code, rec.Body)
			}
		})
	}
}

type lineupJSON struct {
	ID, Map, ThrowLayer, TargetLayer, Title, Description string
	GrenadeType, Side, Technique, Strength               string
	Throw, Target                                        struct{ X, Y, Z float64 }
	Pitch, Yaw                                           float64
	Tags                                                 []string
	CreatedAt, UpdatedAt                                 time.Time
}

func checkTestLineup(t *testing.T, raw []byte) {
	t.Helper()
	var got lineupJSON
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("body %s is not a lineup: %v", raw, err)
	}
	if got.ID != lineupID.String() || got.Map != "nuke" || got.ThrowLayer != "default" || got.TargetLayer != "lower" ||
		got.Title != "Vent smoke" || got.Description != "Jump throw." || got.GrenadeType != "smoke" || got.Side != "t" ||
		got.Technique != "jump" || got.Strength != "both_clicks" || got.Pitch != -12.5 || got.Yaw != 90 ||
		got.Throw.X != 1.5 || got.Throw.Y != -2 || got.Throw.Z != 3 || got.Target.X != 4 || got.Target.Y != 5.25 || got.Target.Z != -6 ||
		!slices.Equal(got.Tags, []string{"a-site", "retake"}) || !got.CreatedAt.Equal(testLineup.CreatedAt) || !got.UpdatedAt.Equal(testLineup.UpdatedAt) {
		t.Errorf("lineup = %s", raw)
	}
}

func checkSentInput(t *testing.T, f *fakeLineups) {
	t.Helper()
	want := testLineup.Input
	if f.owner != testUser.ID || f.input.Map != want.Map || f.input.ThrowLayer != want.ThrowLayer || f.input.TargetLayer != want.TargetLayer ||
		f.input.Title != want.Title || f.input.Description != want.Description || f.input.GrenadeType != want.GrenadeType ||
		f.input.Side != want.Side || f.input.Technique != want.Technique || f.input.Strength != want.Strength ||
		!reflect.DeepEqual(f.input.Throw, want.Throw) || !reflect.DeepEqual(f.input.Target, want.Target) || f.input.Pitch != want.Pitch || f.input.Yaw != want.Yaw ||
		!slices.Equal(f.input.Tags, want.Tags) {
		t.Errorf("the service got owner %v and input %+v, want the logged-in user and %+v", f.owner, f.input, want)
	}
}

func TestListLineups(t *testing.T) {
	t.Run("returns the lineups", func(t *testing.T) {
		f := &fakeLineups{list: []lineups.Lineup{testLineup}}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups", "", true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
		}
		var list []json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 {
			t.Fatalf("body = %s, want one lineup", rec.Body)
		}
		checkTestLineup(t, list[0])
		if f.owner != testUser.ID {
			t.Errorf("listed the lineups of %v, want the logged-in user", f.owner)
		}
	})

	t.Run("no lineups is an empty list", func(t *testing.T) {
		rec := send(newLineupServer(&fakeLineups{}, &fakeAuth{}), http.MethodGet, "/lineups", "", true)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("answer = %d %q, want 200 []", rec.Code, rec.Body)
		}
	})
}

func TestCreateLineup(t *testing.T) {
	t.Run("creates the lineup for the logged-in user", func(t *testing.T) {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, "/lineups", lineupBody, true)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
		}
		checkTestLineup(t, rec.Body.Bytes())
		checkSentInput(t, f)
	})

	t.Run("a missing description and tags arrive as empty", func(t *testing.T) {
		f := &fakeLineups{}
		body := `{"map":"nuke","throwLayer":"default","targetLayer":"default","title":"T","grenadeType":"flash","side":"ct","technique":"run","strength":"left_click",
			"throw":{"x":0,"y":0,"z":0},"target":{"x":1,"y":1,"z":1},"pitch":0,"yaw":0}`

		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, "/lineups", body, true)

		if rec.Code != http.StatusCreated || f.input.Description != "" || len(f.input.Tags) != 0 || f.input.GrenadeType != dbgen.GrenadeTypeFlash {
			t.Errorf("answer = %d, input = %+v", rec.Code, f.input)
		}
	})

	t.Run("invalid data", func(t *testing.T) {
		f := &fakeLineups{err: errors.Join(lineups.ErrInvalidInput, errors.New("the title must not be empty"))}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, "/lineups", lineupBody, true)

		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_input" || !strings.Contains(rec.Body.String(), "the title must not be empty") {
			t.Errorf("answer = %d %s, want 400 invalid_input with the reason", rec.Code, rec.Body)
		}
	})

	t.Run("a malformed body", func(t *testing.T) {
		rec := send(newLineupServer(&fakeLineups{}, &fakeAuth{}), http.MethodPost, "/lineups", "{", true)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_request" {
			t.Errorf("answer = %d %s, want 400 invalid_request", rec.Code, rec.Body)
		}
	})
}

func TestGetLineup(t *testing.T) {
	t.Run("returns the lineup", func(t *testing.T) {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, lineupPath, "", true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
		}
		checkTestLineup(t, rec.Body.Bytes())
		if f.owner != testUser.ID || f.id != lineupID {
			t.Errorf("asked for %v of %v, want the id of the path and the logged-in user", f.id, f.owner)
		}
	})

	t.Run("an unknown altitude is left out", func(t *testing.T) {
		var out struct{ Throw map[string]float64 }
		body := strings.Replace(lineupBody, `"y":-2,"z":3`, `"y":-2`, 1)
		f := &fakeLineups{echo: true}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPut, lineupPath, body, true)

		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if _, hasZ := out.Throw["z"]; f.input.Throw.Z != nil || hasZ || out.Throw["x"] != 1.5 {
			t.Errorf("input = %+v, answer = %s, want a throw position without z", f.input.Throw, rec.Body)
		}
	})

	t.Run("an unknown or foreign lineup", func(t *testing.T) {
		f := &fakeLineups{err: lineups.ErrNotFound}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, lineupPath, "", true)
		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("answer = %d %s, want 404 not_found", rec.Code, rec.Body)
		}
	})

	t.Run("an id that is not a UUID", func(t *testing.T) {
		rec := send(newLineupServer(&fakeLineups{}, &fakeAuth{}), http.MethodGet, "/lineups/not-a-uuid", "", true)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_request" {
			t.Errorf("answer = %d %s, want 400 invalid_request", rec.Code, rec.Body)
		}
	})
}

func TestUpdateLineup(t *testing.T) {
	t.Run("replaces the lineup", func(t *testing.T) {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPut, lineupPath, lineupBody, true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
		}
		checkTestLineup(t, rec.Body.Bytes())
		checkSentInput(t, f)
		if f.id != lineupID {
			t.Errorf("updated %v, want the id of the path", f.id)
		}
	})

	t.Run("invalid data", func(t *testing.T) {
		f := &fakeLineups{err: errors.Join(lineups.ErrInvalidInput, errors.New("unknown map"))}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPut, lineupPath, lineupBody, true)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_input" {
			t.Errorf("answer = %d %s, want 400 invalid_input", rec.Code, rec.Body)
		}
	})

	t.Run("an unknown or foreign lineup", func(t *testing.T) {
		f := &fakeLineups{err: lineups.ErrNotFound}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPut, lineupPath, lineupBody, true)
		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("answer = %d %s, want 404 not_found", rec.Code, rec.Body)
		}
	})
}

func TestDeleteLineup(t *testing.T) {
	t.Run("deletes the lineup", func(t *testing.T) {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodDelete, lineupPath, "", true)

		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Errorf("answer = %d %q, want 204 without a body", rec.Code, rec.Body)
		}
		if f.owner != testUser.ID || f.id != lineupID {
			t.Errorf("deleted %v of %v, want the id of the path and the logged-in user", f.id, f.owner)
		}
	})

	t.Run("an unknown or foreign lineup", func(t *testing.T) {
		f := &fakeLineups{err: lineups.ErrNotFound}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodDelete, lineupPath, "", true)
		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("answer = %d %s, want 404 not_found", rec.Code, rec.Body)
		}
	})
}

var _ = httptest.NewRecorder
