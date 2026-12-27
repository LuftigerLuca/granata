package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

var (
	stratID      = uuid.MustParse("88888888-8888-8888-8888-888888888888")
	stratPath    = "/strats/" + stratID.String()
	newStratBody = `{"map":"mirage","side":"t","name":"A execute","description":"Fast."}`

	testStrat = strats.Strat{
		ID: stratID, New: strats.New{Map: "mirage", Side: dbgen.TeamSideT, Text: strats.Text{Name: "A execute", Description: "Fast."}},
		Version: 3, PhaseCount: 2, Editable: true, CreatedAt: lineupMadeAt, UpdatedAt: lineupMadeAt,
	}
	stratJSON = `{"createdAt":"2031-02-03T04:05:06Z","description":"Fast.","editable":true,"id":"` + stratID.String() +
		`","live":false,"map":"mirage","name":"A execute","phaseCount":2,"side":"t","updatedAt":"2031-02-03T04:05:06Z","version":3}`

	throwID  = uuid.MustParse("99999999-9999-9999-9999-999999999999")
	testPlan = stratplan.Plan{
		Players: []stratplan.Player{{Slot: 1, Name: "Entry"}},
		Phases: []stratplan.Phase{
			{
				ID: stratID, Name: "Default", Note: "Slow.",
				Moves: []stratplan.Move{{Slot: 1, Note: "Peek", Path: []stratplan.Point{{X: 1, Y: 2, Layer: "default"}}, View: new(90.0)}},
				Throws: []stratplan.Throw{
					{ID: throwID, Slot: 1, GrenadeType: "smoke", From: stratplan.Point{X: 1, Y: 2, Layer: "default"}, To: stratplan.Point{X: 3, Y: 4, Layer: "default"}, LineupID: uuid.NullUUID{UUID: lineupID, Valid: true}},
					{ID: mediaID, Slot: 1, GrenadeType: "he", From: stratplan.Point{Layer: "default"}, To: stratplan.Point{Layer: "default"}},
				},
				Enemies: []stratplan.Enemy{{ID: setID, Position: stratplan.Point{X: 5, Y: 6, Layer: "default"}, Text: "AWP"}},
				Bomb:    stratplan.Bomb{Carrier: new(1), Planted: &stratplan.Point{X: 7, Y: 8, Layer: "default"}},
			},
			{ID: lineupID, Moves: []stratplan.Move{}, Throws: []stratplan.Throw{}, Enemies: []stratplan.Enemy{}},
		},
	}
	planJSON = `{"phases":[{"bomb":{"carrier":1,"planted":{"layer":"default","x":7,"y":8}},` +
		`"enemies":[{"id":"` + setID.String() + `","position":{"layer":"default","x":5,"y":6},"text":"AWP"}],"id":"` + stratID.String() + `",` +
		`"moves":[{"note":"Peek","path":[{"layer":"default","x":1,"y":2}],"slot":1,"view":90}],"name":"Default","note":"Slow.",` +
		`"throws":[{"from":{"layer":"default","x":1,"y":2},"grenadeType":"smoke","id":"` + throwID.String() + `","lineupId":"` + lineupID.String() + `","slot":1,"to":{"layer":"default","x":3,"y":4}},` +
		`{"from":{"layer":"default","x":0,"y":0},"grenadeType":"he","id":"` + mediaID.String() + `","slot":1,"to":{"layer":"default","x":0,"y":0}}]},` +
		`{"bomb":{},"enemies":[],"id":"` + lineupID.String() + `","moves":[],"name":"","note":"","throws":[]}],"players":[{"name":"Entry","slot":1}]}`
	stratBody = `{"version":3,"name":"A execute","description":"Fast.","plan":` + planJSON + `}`

	stratEndpoints = []endpoint{
		{"list", http.MethodGet, "/strats", ""},
		{"create", http.MethodPost, "/strats", newStratBody},
		{"get", http.MethodGet, stratPath, ""},
		{"update", http.MethodPut, stratPath, stratBody},
		{"delete", http.MethodDelete, stratPath, ""},
		{"copy", http.MethodPost, stratPath + "/copy", ""},
	}
)

// fakeStrats answers with a fixed strat and records what it was asked.
type fakeStrats struct {
	err   error
	title string // the title of the lineup in the plan
	// foreign makes the strat belong to somebody else.
	foreign bool
	// admin makes a foreign strat editable.
	admin bool

	user, id uuid.UUID
	filter   strats.Filter
	created  strats.New
	started  stratplan.Plan // only when it is not the empty one
	update   strats.Update
}

func (f *fakeStrats) plan() stratplan.Plan {
	plan := testPlan
	if f.title != "" {
		throw := testPlan.Phases[0].Throws[0]
		throw.LineupTitle = f.title
		plan.Phases = []stratplan.Phase{{Throws: []stratplan.Throw{throw}}}
	}
	return plan
}

func (f *fakeStrats) Create(_ context.Context, owner uuid.UUID, in strats.New, plan stratplan.Plan) (strats.Strat, error) {
	f.user, f.created = owner, in
	if len(plan.Players) != stratplan.MaxPlayers {
		f.started = plan
	}
	return testStrat, f.err
}

func (f *fakeStrats) List(_ context.Context, viewer access.User, filter strats.Filter) ([]strats.Strat, error) {
	f.user, f.filter = viewer.ID, filter
	return []strats.Strat{testStrat}, f.err
}

func (f *fakeStrats) Get(_ context.Context, viewer access.User, id uuid.UUID) (strats.Strat, stratplan.Plan, error) {
	f.user, f.id = viewer.ID, id
	strat := testStrat
	if f.foreign {
		strat.Editable, strat.Owner = f.admin, "bobby"
	}
	return strat, f.plan(), f.err
}

func (f *fakeStrats) Update(_ context.Context, user access.User, id uuid.UUID, in strats.Update) (strats.Strat, stratplan.Plan, error) {
	f.user, f.id, f.update = user.ID, id, in
	return testStrat, f.plan(), f.err
}

func (f *fakeStrats) Delete(_ context.Context, user access.User, id uuid.UUID) error {
	f.user, f.id = user.ID, id
	return f.err
}

func (f *fakeStrats) Copy(_ context.Context, user, source uuid.UUID) (strats.Strat, error) {
	f.user, f.id = user, source
	return testStrat, f.err
}

func newStratServer(f *fakeStrats, a *fakeAuth) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, f, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
}

func TestStratEndpoints(t *testing.T) {
	details := `{"plan":` + planJSON + `,"strat":` + stratJSON + `}`
	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		answer             string
		want               fakeStrats
	}{
		"list":               {http.MethodGet, "/strats", "", http.StatusOK, "[" + stratJSON + "]", fakeStrats{}},
		"filtered list":      {http.MethodGet, "/strats?map=mirage&side=ct", "", http.StatusOK, "[" + stratJSON + "]", fakeStrats{filter: strats.Filter{Map: "mirage", Side: "ct"}}},
		"create":             {http.MethodPost, "/strats", newStratBody, http.StatusCreated, stratJSON, fakeStrats{created: testStrat.New}},
		"create with a plan": {http.MethodPost, "/strats", strings.TrimSuffix(newStratBody, "}") + `,"plan":` + planJSON + "}", http.StatusCreated, stratJSON, fakeStrats{created: testStrat.New, started: testPlan}},
		"get":                {http.MethodGet, stratPath, "", http.StatusOK, details, fakeStrats{id: stratID}},
		"update":             {http.MethodPut, stratPath, stratBody, http.StatusOK, details, fakeStrats{id: stratID, update: strats.Update{Version: 3, Text: testStrat.Text, Plan: testPlan}}},
		"delete":             {http.MethodDelete, stratPath, "", http.StatusNoContent, "", fakeStrats{id: stratID}},
		"copy":               {http.MethodPost, stratPath + "/copy", "", http.StatusCreated, stratJSON, fakeStrats{id: stratID}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeStrats{}
			rec := send(newStratServer(f, &fakeAuth{}), tc.method, tc.path, tc.body, true)
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.answer {
				t.Errorf("answer = %d %s\nwant     %d %s", rec.Code, rec.Body, tc.status, tc.answer)
			}
			tc.want.user = testUser.ID
			if !reflect.DeepEqual(*f, tc.want) {
				t.Errorf("the service got %+v\nwant            %+v", *f, tc.want)
			}
		})
	}
}

func TestAThrowNamesItsLineup(t *testing.T) {
	rec := send(newStratServer(&fakeStrats{title: "Window smoke"}, &fakeAuth{}), http.MethodGet, stratPath, "", true)
	var got struct {
		Plan struct {
			Phases []struct {
				Throws []struct{ LineupTitle string }
			}
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Plan.Phases[0].Throws[0].LineupTitle != "Window smoke" {
		t.Errorf("answer = %s, %v, want the title of the lineup", rec.Body, err)
	}
}

func TestStratEndpointsNeedASession(t *testing.T) {
	for _, e := range stratEndpoints {
		f := &fakeStrats{}
		rec := send(newStratServer(f, &fakeAuth{}), e.method, e.path, e.body, false)
		if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" || f.user != uuid.Nil {
			t.Errorf("%s without a session = %d %s", e.name, rec.Code, rec.Body)
		}
		rec = send(newStratServer(f, &fakeAuth{authenticateErr: errors.New("boom")}), e.method, e.path, e.body, true)
		if rec.Code != http.StatusInternalServerError || f.user != uuid.Nil {
			t.Errorf("%s when the check fails = %d %s", e.name, rec.Code, rec.Body)
		}
	}
}

func TestStratEndpointsReportUnexpectedFailures(t *testing.T) {
	for _, e := range stratEndpoints {
		rec := send(newStratServer(&fakeStrats{err: errors.New("boom")}, &fakeAuth{}), e.method, e.path, e.body, true)
		if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal_error" {
			t.Errorf("%s = %d %s, want 500 internal_error", e.name, rec.Code, rec.Body)
		}
	}
}

func TestStratErrorsSayWhatIsWrong(t *testing.T) {
	for want, tc := range map[string]struct {
		err    error
		status int
	}{
		"invalid_input": {errors.Join(strats.ErrInvalidInput, errors.New("no name")), http.StatusBadRequest},
		"forbidden":     {strats.ErrForbidden, http.StatusForbidden},
		"not_found":     {strats.ErrNotFound, http.StatusNotFound},
		"outdated":      {strats.ErrOutdated, http.StatusConflict},
	} {
		rec := send(newStratServer(&fakeStrats{err: tc.err}, &fakeAuth{}), http.MethodPut, stratPath, stratBody, true)
		if rec.Code != tc.status || errorCode(t, rec) != want {
			t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, tc.status, want)
		}
	}
	rec := send(newLineupServer(&fakeLineups{err: lineups.ErrInStrat}, &fakeAuth{}), http.MethodPut, lineupPath, lineupBody, true)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "lineup_in_strat" {
		t.Errorf("answer = %d %s, want 409 lineup_in_strat", rec.Code, rec.Body)
	}
}
