package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

var (
	reviewPath = lineupPath + "/reviews"
	reviewBody = `{"grade":"good"}`
	duePath    = "/reviews/due"
)

func (f *fakeLineups) Review(_ context.Context, user, lineup uuid.UUID, grade srs.Grade) (lineups.Progress, error) {
	f.owner, f.id, f.grade = user, lineup, grade
	reviewed := testProgress
	reviewed.DueOn = time.Date(2031, 2, 9, 0, 0, 0, 0, time.UTC)
	return reviewed, f.err
}

func (f *fakeLineups) Due(_ context.Context, user uuid.UUID, limit int) (lineups.Page, error) {
	f.owner, f.limit = user, limit
	return lineups.Page{Lineups: []lineups.Lineup{testLineup}, HasMore: true}, f.err
}

func TestReviewLineup(t *testing.T) {
	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, reviewPath, reviewBody, true)

	if want := `{"dueOn":"2031-02-09","favorite":true,"status":"learning"}`; rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("answer = %d %s, want 200 %s", rec.Code, rec.Body, want)
	}
	if f.owner != testUser.ID || f.id != lineupID || f.grade != srs.Good {
		t.Errorf("the service got %v, %v, %q", f.owner, f.id, f.grade)
	}
}

func TestListDueLineups(t *testing.T) {
	for query, limit := range map[string]int{"": lineups.DefaultPageSize, "?limit=7": 7} {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, duePath+query, "", true)

		var page struct {
			Items   []json.RawMessage
			HasMore bool
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || rec.Code != http.StatusOK || len(page.Items) != 1 || !page.HasMore {
			t.Fatalf("answer = %d %s", rec.Code, rec.Body)
		}
		checkTestLineup(t, page.Items[0])
		if f.owner != testUser.ID || f.limit != limit {
			t.Errorf("%q: the service got %v and the limit %d", query, f.owner, f.limit)
		}
	}
}
