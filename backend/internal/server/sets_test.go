package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

var (
	setID         = uuid.MustParse("77777777-7777-7777-7777-777777777777")
	setPath       = "/sets/" + setID.String()
	setLineupPath = setPath + "/lineups/" + lineupID.String()
	setBody       = `{"name":"A execute","description":"Fast."}`
	orderBody     = `{"lineupIds":["` + lineupID.String() + `"]}`

	setTeamBody = `{"teamId":"` + teamID.String() + `"}`

	testSet = lineups.Set{
		ID:          setID,
		SetInput:    lineups.SetInput{Name: "A execute", Description: "Fast."},
		LineupCount: 1,
		Editable:    true,
		CreatedAt:   lineupMadeAt,
		UpdatedAt:   lineupMadeAt,
	}
	setJSON = `{"createdAt":"2031-02-03T04:05:06Z","description":"Fast.","editable":true,"id":"` + setID.String() + `","lineupCount":1,"name":"A execute","updatedAt":"2031-02-03T04:05:06Z"}`
)

func (f *fakeLineups) CreateSet(_ context.Context, owner uuid.UUID, in lineups.SetInput) (lineups.Set, error) {
	f.owner, f.setInput = owner, in
	return testSet, f.err
}

func (f *fakeLineups) UpdateSet(_ context.Context, owner, id uuid.UUID, in lineups.SetInput) (lineups.Set, error) {
	f.owner, f.id, f.setInput = owner, id, in
	return testSet, f.err
}

func (f *fakeLineups) ShareSetWithTeam(_ context.Context, owner, id uuid.UUID, team uuid.NullUUID) error {
	f.owner, f.id = owner, id
	if team.Valid {
		f.order = []uuid.UUID{team.UUID}
	}
	return f.err
}

func (f *fakeLineups) DeleteSet(_ context.Context, owner, id uuid.UUID) error {
	f.owner, f.id = owner, id
	return f.err
}

func (f *fakeLineups) ListSets(_ context.Context, owner uuid.UUID) ([]lineups.Set, error) {
	f.owner = owner
	return []lineups.Set{testSet}, f.err
}

func (f *fakeLineups) GetSet(_ context.Context, owner, id uuid.UUID) (lineups.Set, []lineups.Lineup, error) {
	f.owner, f.id = owner, id
	if f.set != nil {
		return *f.set, []lineups.Lineup{*f.lineup}, f.err
	}
	return testSet, []lineups.Lineup{testLineup}, f.err
}

func (f *fakeLineups) AddToSet(_ context.Context, owner, set, lineup uuid.UUID) error {
	f.owner, f.id, f.order = owner, set, []uuid.UUID{lineup}
	return f.err
}

func (f *fakeLineups) RemoveFromSet(_ context.Context, owner, set, lineup uuid.UUID) error {
	f.owner, f.id, f.order = owner, set, []uuid.UUID{lineup}
	return f.err
}

func (f *fakeLineups) SortSet(_ context.Context, owner, set uuid.UUID, order []uuid.UUID) error {
	f.owner, f.id, f.order = owner, set, order
	return f.err
}

func TestSetEndpoints(t *testing.T) {
	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		answer             string
		id                 uuid.UUID
		input              lineups.SetInput
		lineups            []uuid.UUID
	}{
		"list":   {method: http.MethodGet, path: "/sets", status: http.StatusOK, answer: "[" + setJSON + "]"},
		"create": {method: http.MethodPost, path: "/sets", body: setBody, status: http.StatusCreated, answer: setJSON, input: testSet.SetInput},
		"create without a description": {
			method: http.MethodPost, path: "/sets", body: `{"name":"X"}`, status: http.StatusCreated, answer: setJSON, input: lineups.SetInput{Name: "X"},
		},
		"update":            {method: http.MethodPut, path: setPath, body: setBody, status: http.StatusOK, answer: setJSON, id: setID, input: testSet.SetInput},
		"delete":            {method: http.MethodDelete, path: setPath, status: http.StatusNoContent, id: setID},
		"sort":              {method: http.MethodPut, path: setPath + "/lineups", body: orderBody, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
		"add":               {method: http.MethodPut, path: setLineupPath, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
		"share with a team": {method: http.MethodPut, path: setPath + "/team", body: setTeamBody, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{teamID}},
		"take back":         {method: http.MethodDelete, path: setPath + "/team", status: http.StatusNoContent, id: setID},
		"remove":            {method: http.MethodDelete, path: setLineupPath, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeLineups{}
			rec := send(newLineupServer(f, &fakeAuth{}), tc.method, tc.path, tc.body, true)

			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.answer {
				t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, tc.status, tc.answer)
			}
			if f.owner != testUser.ID || f.id != tc.id || f.setInput != tc.input || !slices.Equal(f.order, tc.lineups) {
				t.Errorf("the service got owner %v, id %v, input %+v, lineups %v", f.owner, f.id, f.setInput, f.order)
			}
		})
	}
}

func TestGetSet(t *testing.T) {
	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, setPath, "", true)

	var got struct {
		Set     json.RawMessage
		Lineups []json.RawMessage
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || string(got.Set) != setJSON || len(got.Lineups) != 1 {
		t.Fatalf("answer = %d %s, want the set and its lineup", rec.Code, rec.Body)
	}
	checkTestLineup(t, got.Lineups[0])
	if f.owner != testUser.ID || f.id != setID {
		t.Errorf("asked for %v of %v, want the id of the path and the logged-in user", f.id, f.owner)
	}
}

func TestContentOfATeamSaysWhoseItIs(t *testing.T) {
	set, lineup := testSet, testLineup
	set.Owner, set.Team, set.Editable = "bobby", lineups.SetTeam{ID: teamID, Name: "Five Stack"}, false
	lineup.Owner = "carol"
	f := &fakeLineups{set: &set, lineup: &lineup}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, setPath, "", true)
	for _, want := range []string{`"owner":"bobby"`, `"team":{"id":"` + teamID.String() + `","name":"Five Stack"}`, `"editable":false`, `"owner":"carol"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("answer = %s, want it to have %s", rec.Body, want)
		}
	}
}

func TestSetErrorsSayWhatIsWrong(t *testing.T) {
	invalid := errors.Join(lineups.ErrInvalidInput, errors.New("the name must not be empty"))
	rec := send(newLineupServer(&fakeLineups{err: invalid}, &fakeAuth{}), http.MethodPost, "/sets", setBody, true)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_input" || !strings.Contains(rec.Body.String(), "the name must not be empty") {
		t.Errorf("answer = %d %s, want 400 invalid_input with the reason", rec.Code, rec.Body)
	}

	rec = send(newLineupServer(&fakeLineups{err: lineups.ErrSetFull}, &fakeAuth{}), http.MethodPut, setLineupPath, "", true)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "too_many_lineups" {
		t.Errorf("answer = %d %s, want 409 too_many_lineups", rec.Code, rec.Body)
	}
}
