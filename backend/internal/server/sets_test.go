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

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

var (
	setID         = uuid.MustParse("77777777-7777-7777-7777-777777777777")
	setPath       = "/sets/" + setID.String()
	setLineupPath = setPath + "/lineups/" + lineupID.String()
	setBody       = `{"name":"A execute","description":"Fast."}`
	newSetBody    = `{"map":"mirage","name":"A execute","description":"Fast."}`
	orderBody     = `{"lineupIds":["` + lineupID.String() + `"]}`

	testSet = lineups.Set{
		ID:          setID,
		Map:         "mirage",
		SetInput:    lineups.SetInput{Name: "A execute", Description: "Fast."},
		LineupCount: 1,
		Editable:    true,
		CreatedAt:   lineupMadeAt,
		UpdatedAt:   lineupMadeAt,
	}
	setJSON = `{"createdAt":"2031-02-03T04:05:06Z","description":"Fast.","editable":true,"id":"` + setID.String() + `","lineupCount":1,"map":"mirage","name":"A execute","updatedAt":"2031-02-03T04:05:06Z"}`
)

func (f *fakeLineups) CreateSet(_ context.Context, owner uuid.UUID, mapSlug string, in lineups.SetInput) (lineups.Set, error) {
	f.owner, f.setMap, f.setInput = owner, mapSlug, in
	return testSet, f.err
}

func (f *fakeLineups) UpdateSet(_ context.Context, user access.User, id uuid.UUID, in lineups.SetInput) (lineups.Set, error) {
	f.owner, f.id, f.setInput = user.ID, id, in
	return testSet, f.err
}

func (f *fakeLineups) DeleteSet(_ context.Context, user access.User, id uuid.UUID) error {
	f.owner, f.id = user.ID, id
	return f.err
}

func (f *fakeLineups) ListSets(_ context.Context, user access.User) ([]lineups.Set, error) {
	f.owner = user.ID
	return []lineups.Set{testSet}, f.err
}

func (f *fakeLineups) GetSet(_ context.Context, user access.User, id uuid.UUID) (lineups.Set, []lineups.Lineup, error) {
	f.owner, f.id = user.ID, id
	if f.set != nil {
		return *f.set, []lineups.Lineup{*f.lineup}, f.err
	}
	return testSet, []lineups.Lineup{testLineup}, f.err
}

func (f *fakeLineups) AddToSet(_ context.Context, user access.User, set, lineup uuid.UUID) error {
	f.owner, f.id, f.order = user.ID, set, []uuid.UUID{lineup}
	return f.err
}

func (f *fakeLineups) RemoveFromSet(_ context.Context, user access.User, set, lineup uuid.UUID) error {
	f.owner, f.id, f.order = user.ID, set, []uuid.UUID{lineup}
	return f.err
}

func (f *fakeLineups) SortSet(_ context.Context, user access.User, set uuid.UUID, order []uuid.UUID) error {
	f.owner, f.id, f.order = user.ID, set, order
	return f.err
}

func TestSetEndpoints(t *testing.T) {
	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		answer             string
		id                 uuid.UUID
		setMap             string
		input              lineups.SetInput
		lineups            []uuid.UUID
	}{
		"list":   {method: http.MethodGet, path: "/sets", status: http.StatusOK, answer: "[" + setJSON + "]"},
		"create": {method: http.MethodPost, path: "/sets", body: newSetBody, status: http.StatusCreated, answer: setJSON, setMap: "mirage", input: testSet.SetInput},
		"create without a description": {
			method: http.MethodPost, path: "/sets", body: `{"map":"nuke","name":"X"}`, status: http.StatusCreated, answer: setJSON, setMap: "nuke", input: lineups.SetInput{Name: "X"},
		},
		"update": {method: http.MethodPut, path: setPath, body: setBody, status: http.StatusOK, answer: setJSON, id: setID, input: testSet.SetInput},
		"delete": {method: http.MethodDelete, path: setPath, status: http.StatusNoContent, id: setID},
		"sort":   {method: http.MethodPut, path: setPath + "/lineups", body: orderBody, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
		"add":    {method: http.MethodPut, path: setLineupPath, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
		"remove": {method: http.MethodDelete, path: setLineupPath, status: http.StatusNoContent, id: setID, lineups: []uuid.UUID{lineupID}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeLineups{}
			rec := send(newLineupServer(f, &fakeAuth{}), tc.method, tc.path, tc.body, true)

			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.answer {
				t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, tc.status, tc.answer)
			}
			if f.owner != testUser.ID || f.id != tc.id || f.setMap != tc.setMap || f.setInput != tc.input || !slices.Equal(f.order, tc.lineups) {
				t.Errorf("the service got owner %v, id %v, map %q, input %+v, lineups %v", f.owner, f.id, f.setMap, f.setInput, f.order)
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

func TestContentOfOthersSaysWhoseItIs(t *testing.T) {
	set, lineup := testSet, testLineup
	set.Owner, set.Editable = "bobby", false
	lineup.Owner = "carol"
	f := &fakeLineups{set: &set, lineup: &lineup}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, setPath, "", true)
	for _, want := range []string{`"owner":"bobby"`, `"editable":false`, `"owner":"carol"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("answer = %s, want it to have %s", rec.Body, want)
		}
	}
}

func TestSetErrorsSayWhatIsWrong(t *testing.T) {
	invalid := errors.Join(lineups.ErrInvalidInput, errors.New("the name must not be empty"))
	rec := send(newLineupServer(&fakeLineups{err: invalid}, &fakeAuth{}), http.MethodPost, "/sets", newSetBody, true)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_input" || !strings.Contains(rec.Body.String(), "the name must not be empty") {
		t.Errorf("answer = %d %s, want 400 invalid_input with the reason", rec.Code, rec.Body)
	}

	rec = send(newLineupServer(&fakeLineups{err: lineups.ErrSetFull}, &fakeAuth{}), http.MethodPut, setLineupPath, "", true)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "too_many_lineups" {
		t.Errorf("answer = %d %s, want 409 too_many_lineups", rec.Code, rec.Body)
	}

	rec = send(newLineupServer(&fakeLineups{err: lineups.ErrOtherMap}, &fakeAuth{}), http.MethodPut, setLineupPath, "", true)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "other_map" {
		t.Errorf("answer = %d %s, want 409 other_map", rec.Code, rec.Body)
	}

	rec = send(newLineupServer(&fakeLineups{err: lineups.ErrInSet}, &fakeAuth{}), http.MethodPut, lineupPath, lineupBody, true)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "lineup_in_set" {
		t.Errorf("answer = %d %s, want 409 lineup_in_set", rec.Code, rec.Body)
	}
}
