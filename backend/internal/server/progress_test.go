package server_test

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

var (
	progressPath = lineupPath + "/progress"
	testProgress = lineups.Progress{Status: dbgen.LearningStatusLearning, Favorite: true}
	progressJSON = `{"favorite":true,"status":"learning"}`
)

func (f *fakeLineups) UpdateProgress(_ context.Context, user, lineup uuid.UUID, change lineups.ProgressChange) (lineups.Progress, error) {
	f.owner, f.id, f.progress = user, lineup, change
	return testProgress, f.err
}

func TestUpdateProgress(t *testing.T) {
	for body, want := range map[string]lineups.ProgressChange{
		`{}`:                 {},
		`{"status":"known"}`: {Status: new(dbgen.LearningStatusKnown)},
		`{"favorite":false}`: {Favorite: new(false)},
		progressJSON:         {Status: new(dbgen.LearningStatusLearning), Favorite: new(true)},
	} {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPatch, progressPath, body, true)

		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != progressJSON {
			t.Errorf("%s = %d %s, want 200 %s", body, rec.Code, rec.Body, progressJSON)
		}
		if f.owner != testUser.ID || f.id != lineupID || !reflect.DeepEqual(f.progress, want) {
			t.Errorf("%s: the service got %v, %v, %+v", body, f.owner, f.id, f.progress)
		}
	}
}

func TestALineupHasTheProgressOfItsOwner(t *testing.T) {
	learned := testLineup
	learned.Progress = &testProgress
	f := &fakeLineups{page: lineups.Page{Lineups: []lineups.Lineup{learned, testLineup}}}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups", "", true)

	if body := rec.Body.String(); !strings.Contains(body, `"progress":`+progressJSON) || strings.Count(body, "progress") != 1 {
		t.Errorf("answer = %s, want the progress only where there is one", body)
	}
}
