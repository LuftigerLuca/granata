package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/imaging"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

var (
	lineupID     = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	lineupPath   = "/lineups/" + lineupID.String()
	mediaID      = uuid.MustParse("66666666-6666-6666-6666-666666666666")
	mediaPath    = lineupPath + "/media/" + mediaID.String()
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
		Media:     []lineups.Media{{ID: mediaID}},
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
	page lineups.Page
	tags []string
	err  error
	echo bool // Update answers with the input instead of the fixed lineup

	owner uuid.UUID
	id    uuid.UUID
	media uuid.UUID
	input lineups.Input
	data  []byte

	filter  lineups.Filter
	mapSlug string

	progress lineups.ProgressChange
	grade    srs.Grade
	limit    int
	setInput lineups.SetInput
	set      *lineups.Set // GetSet answers with these if they are set
	lineup   *lineups.Lineup
	order    []uuid.UUID

	notCopied  bool   // whether shared content is missing in the library
	created    bool   // whether a copy is new
	shareToken string // the token that the service answers with
	token      string // the token that the service was asked for
}

func (f *fakeLineups) AddMedia(_ context.Context, owner, lineup uuid.UUID, data []byte) (lineups.Media, error) {
	f.owner, f.id, f.data = owner, lineup, data
	return testLineup.Media[0], f.err
}

func (f *fakeLineups) ReadMedia(_ context.Context, owner, lineup, media uuid.UUID) ([]byte, error) {
	f.owner, f.id, f.media = owner, lineup, media
	return []byte("webp data"), f.err
}

func (f *fakeLineups) DeleteMedia(_ context.Context, owner, lineup, media uuid.UUID) error {
	f.owner, f.id, f.media = owner, lineup, media
	return f.err
}

func (f *fakeLineups) Create(_ context.Context, owner uuid.UUID, in lineups.Input) (lineups.Lineup, error) {
	f.owner, f.input = owner, in
	return testLineup, f.err
}

func (f *fakeLineups) CreateAll(_ context.Context, owner uuid.UUID, inputs []lineups.Input) ([]lineups.Lineup, error) {
	f.owner, f.input = owner, inputs[len(inputs)-1]
	return slices.Repeat([]lineups.Lineup{testLineup}, len(inputs)), f.err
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

func (f *fakeLineups) List(_ context.Context, owner uuid.UUID, filter lineups.Filter) (lineups.Page, error) {
	f.owner, f.filter = owner, filter
	return f.page, f.err
}

func (f *fakeLineups) Tags(_ context.Context, owner uuid.UUID, mapSlug string) ([]string, error) {
	f.owner, f.mapSlug = owner, mapSlug
	return f.tags, f.err
}

func (f *fakeLineups) Delete(_ context.Context, owner, id uuid.UUID) error {
	f.owner, f.id = owner, id
	return f.err
}

func newLineupServer(f *fakeLineups, a *fakeAuth) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, f, &fakeDemos{}, &fakeTeams{}, server.Options{})
}

type endpoint struct {
	name, method, path, body string
}

var lineupEndpoints = []endpoint{
	{"list", http.MethodGet, "/lineups", ""},
	{"list tags", http.MethodGet, "/tags", ""},
	{"list sets", http.MethodGet, "/sets", ""},
	{"create set", http.MethodPost, "/sets", setBody},
	{"get set", http.MethodGet, setPath, ""},
	{"update set", http.MethodPut, setPath, setBody},
	{"delete set", http.MethodDelete, setPath, ""},
	{"sort set", http.MethodPut, setPath + "/lineups", orderBody},
	{"add to set", http.MethodPut, setLineupPath, ""},
	{"share set with team", http.MethodPut, setPath + "/team", setTeamBody},
	{"take set back", http.MethodDelete, setPath + "/team", ""},
	{"remove from set", http.MethodDelete, setLineupPath, ""},
	{"create", http.MethodPost, "/lineups", lineupBody},
	{"create several", http.MethodPost, "/lineups/batch", "[" + lineupBody + "]"},
	{"get", http.MethodGet, lineupPath, ""},
	{"update", http.MethodPut, lineupPath, lineupBody},
	{"delete", http.MethodDelete, lineupPath, ""},
	{"update progress", http.MethodPatch, progressPath, progressJSON},
	{"summarize progress", http.MethodGet, "/progress", ""},
	{"review", http.MethodPost, reviewPath, reviewBody},
	{"list due", http.MethodGet, duePath, ""},
	{"add media", http.MethodPost, lineupPath + "/media", "image data"},
	{"read media", http.MethodGet, mediaPath, ""},
	{"delete media", http.MethodDelete, mediaPath, ""},
	{"get share of lineup", http.MethodGet, lineupPath + "/share", ""},
	{"share lineup", http.MethodPut, lineupPath + "/share", ""},
	{"unshare lineup", http.MethodDelete, lineupPath + "/share", ""},
	{"get share of set", http.MethodGet, setPath + "/share", ""},
	{"share set", http.MethodPut, setPath + "/share", ""},
	{"unshare set", http.MethodDelete, setPath + "/share", ""},
	{"get shared lineup", http.MethodGet, sharedLineupPath, ""},
	{"get shared set", http.MethodGet, sharedSetPath, ""},
	{"copy shared lineup", http.MethodPost, sharedLineupPath + "/copy", ""},
	{"copy shared set", http.MethodPost, sharedSetPath + "/copy", ""},
	{"read media of shared lineup", http.MethodGet, sharedLineupPath + sharedMedia, ""},
	{"read media of shared set", http.MethodGet, sharedSetPath + sharedMedia, ""},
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
				if f.owner != uuid.Nil || f.token != "" {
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
	Media                                                []struct{ ID string }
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
		!slices.Equal(got.Tags, []string{"a-site", "retake"}) || len(got.Media) != 1 || got.Media[0].ID != mediaID.String() || !got.CreatedAt.Equal(testLineup.CreatedAt) || !got.UpdatedAt.Equal(testLineup.UpdatedAt) {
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
		f := &fakeLineups{page: lineups.Page{Lineups: []lineups.Lineup{testLineup}, HasMore: true}}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups", "", true)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
		}
		var page struct {
			Items   []json.RawMessage
			HasMore bool
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || !page.HasMore {
			t.Fatalf("body = %s, want one lineup and more to come", rec.Body)
		}
		checkTestLineup(t, page.Items[0])
		if want := (lineups.Filter{Limit: lineups.DefaultPageSize}); !reflect.DeepEqual(f.filter, want) {
			t.Errorf("filter = %+v, want %+v", f.filter, want)
		}
		if f.owner != testUser.ID {
			t.Errorf("listed the lineups of %v, want the logged-in user", f.owner)
		}
	})

	t.Run("no lineups is an empty list", func(t *testing.T) {
		rec := send(newLineupServer(&fakeLineups{}, &fakeAuth{}), http.MethodGet, "/lineups", "", true)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"hasMore":false,"items":[]}` {
			t.Errorf("answer = %d %q, want 200 and an empty list", rec.Code, rec.Body)
		}
	})

	t.Run("passes the filters on", func(t *testing.T) {
		f := &fakeLineups{}
		path := "/lineups?map=nuke&grenadeType=smoke&grenadeType=he&side=ct&tag=a-site&tag=retake&q=vent%20x&limit=7&offset=14"
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, path, "", true)

		want := lineups.Filter{
			Map: "nuke", GrenadeTypes: []dbgen.GrenadeType{dbgen.GrenadeTypeSmoke, dbgen.GrenadeTypeHe}, Side: dbgen.TeamSideCt,
			Tags: []string{"a-site", "retake"}, Search: "vent x", Limit: 7, Offset: 14,
		}
		if rec.Code != http.StatusOK || !reflect.DeepEqual(f.filter, want) {
			t.Errorf("status = %d, filter = %+v, want %+v", rec.Code, f.filter, want)
		}
	})

	t.Run("an invalid filter", func(t *testing.T) {
		f := &fakeLineups{err: errors.Join(lineups.ErrInvalidInput, errors.New("unknown side"))}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups?side=x", "", true)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_input" || !strings.Contains(rec.Body.String(), "unknown side") {
			t.Errorf("answer = %d %s, want 400 invalid_input with the reason", rec.Code, rec.Body)
		}
	})

	t.Run("a limit that is not a number", func(t *testing.T) {
		rec := send(newLineupServer(&fakeLineups{}, &fakeAuth{}), http.MethodGet, "/lineups?limit=many", "", true)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_request" {
			t.Errorf("answer = %d %s, want 400 invalid_request", rec.Code, rec.Body)
		}
	})
}

func TestListTags(t *testing.T) {
	for name, tc := range map[string]struct {
		tags    []string
		path    string
		mapSlug string
		want    string
	}{
		"of a map":    {[]string{"a-site", "retake"}, "/tags?map=nuke", "nuke", `["a-site","retake"]`},
		"without any": {nil, "/tags", "", `[]`},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeLineups{tags: tc.tags}
			rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, tc.path, "", true)

			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != tc.want {
				t.Errorf("answer = %d %s, want 200 %s", rec.Code, rec.Body, tc.want)
			}
			if f.owner != testUser.ID || f.mapSlug != tc.mapSlug {
				t.Errorf("asked for %q of %v, want %q of the logged-in user", f.mapSlug, f.owner, tc.mapSlug)
			}
		})
	}
}

func TestCreateLineups(t *testing.T) {
	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, "/lineups/batch", "[{},"+lineupBody+"]", true)

	var created []json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || rec.Code != http.StatusCreated || len(created) != 2 {
		t.Fatalf("answer = %d %s, want 201 with two lineups", rec.Code, rec.Body)
	}
	checkTestLineup(t, created[1])
	checkSentInput(t, f)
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

func TestAddLineupMedia(t *testing.T) {
	path := lineupPath + "/media"

	t.Run("passes the file on", func(t *testing.T) {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, path, "image data", true)

		if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), mediaID.String()) {
			t.Errorf("answer = %d %s, want 201 with the id", rec.Code, rec.Body)
		}
		if f.owner != testUser.ID || f.id != lineupID || string(f.data) != "image data" {
			t.Errorf("the service got %v, %v, %q", f.owner, f.id, f.data)
		}
	})

	t.Run("the size limit", func(t *testing.T) {
		f := &fakeLineups{}
		if rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, path, strings.Repeat("a", 10_000_000), true); rec.Code != http.StatusCreated {
			t.Errorf("10 MB = %d, want 201", rec.Code)
		}
		f = &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, path, strings.Repeat("a", 10_000_001), true)
		if rec.Code != http.StatusRequestEntityTooLarge || errorCode(t, rec) != "too_large" || f.data != nil {
			t.Errorf("more than 10 MB = %d %s, want 413 without asking the service", rec.Code, rec.Body)
		}
	})

	t.Run("a content type that is not an image", func(t *testing.T) {
		f := &fakeLineups{}
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("image data"))
		req.Header.Set("Content-Type", "text/plain")
		req.AddCookie(&http.Cookie{Name: "granata_session", Value: "token"}) //nolint:gosec // a request cookie carries no attributes
		rec := httptest.NewRecorder()
		newLineupServer(f, &fakeAuth{}).ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType || f.data != nil {
			t.Errorf("answer = %d %s, want 415 without asking the service", rec.Code, rec.Body)
		}
	})

	t.Run("the connection breaks", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, path, iotest.ErrReader(errors.New("gone")))
		req.Header.Set("Content-Type", "image/png")
		req.AddCookie(&http.Cookie{Name: "granata_session", Value: "token"}) //nolint:gosec // a request cookie carries no attributes
		rec := httptest.NewRecorder()
		newLineupServer(&fakeLineups{}, &fakeAuth{}).ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})

	for _, tt := range []struct {
		err    error
		status int
		code   string
	}{
		{imaging.ErrUnsupportedType, http.StatusUnsupportedMediaType, "unsupported_type"},
		{fmt.Errorf("%w: internal detail", imaging.ErrDamaged), http.StatusBadRequest, "invalid_image"},
		{imaging.ErrTooLarge, http.StatusRequestEntityTooLarge, "too_large"},
		{lineups.ErrMediaLimit, http.StatusConflict, "media_limit"},
		{lineups.ErrNotFound, http.StatusNotFound, "not_found"},
	} {
		t.Run(tt.code, func(t *testing.T) {
			rec := send(newLineupServer(&fakeLineups{err: tt.err}, &fakeAuth{}), http.MethodPost, path, "x", true)
			if rec.Code != tt.status || errorCode(t, rec) != tt.code || strings.Contains(rec.Body.String(), "internal detail") {
				t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

func TestReadAndDeleteLineupMedia(t *testing.T) {
	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, mediaPath, "", true)
	if rec.Code != http.StatusOK || rec.Body.String() != "webp data" || rec.Header().Get("Content-Type") != "image/webp" ||
		rec.Header().Get("Cache-Control") != "private, max-age=3600" {
		t.Errorf("answer = %d %v %q", rec.Code, rec.Header(), rec.Body)
	}
	if f.owner != testUser.ID || f.id != lineupID || f.media != mediaID {
		t.Errorf("read %v, %v, %v", f.owner, f.id, f.media)
	}

	f = &fakeLineups{}
	rec = send(newLineupServer(f, &fakeAuth{}), http.MethodDelete, mediaPath, "", true)
	if rec.Code != http.StatusNoContent || f.owner != testUser.ID || f.id != lineupID || f.media != mediaID {
		t.Errorf("delete = %d of %v, %v, %v", rec.Code, f.owner, f.id, f.media)
	}

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := send(newLineupServer(&fakeLineups{err: lineups.ErrNotFound}, &fakeAuth{}), method, mediaPath, "", true)
		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("%s of an unknown screenshot = %d %s, want 404", method, rec.Code, rec.Body)
		}
	}
}
