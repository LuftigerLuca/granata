package server_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

var (
	favoritePath = lineupPath + "/favorite"
	favoriteBody = `{"favorite":true}`
)

func (f *fakeLineups) SetFavorite(_ context.Context, user, lineup uuid.UUID, favorite bool) error {
	f.owner, f.id, f.favorite = user, lineup, favorite
	return f.err
}

func TestSetLineupFavorite(t *testing.T) {
	for _, want := range []bool{true, false} {
		f := &fakeLineups{favorite: !want}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPut, favoritePath, fmt.Sprintf(`{"favorite":%v}`, want), true)

		if rec.Code != http.StatusNoContent {
			t.Errorf("answer = %d %s, want 204", rec.Code, rec.Body)
		}
		if f.owner != testUser.ID || f.id != lineupID || f.favorite != want {
			t.Errorf("the service got %v, %v, %v", f.owner, f.id, f.favorite)
		}
	}
}

func TestALineupSaysWhetherItIsAFavorite(t *testing.T) {
	marked, plain := testLineup, testLineup
	marked.Favorite, plain.Favorite = new(true), new(false)
	f := &fakeLineups{page: lineups.Page{Lineups: []lineups.Lineup{marked, plain, testLineup}}}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups", "", true)

	body := rec.Body.String()
	if !strings.Contains(body, `"favorite":true`) || !strings.Contains(body, `"favorite":false`) || strings.Count(body, "favorite") != 2 {
		t.Errorf("answer = %s, want the mark only where it is known", body)
	}
}
