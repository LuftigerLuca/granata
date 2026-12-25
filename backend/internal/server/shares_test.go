package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

const (
	shareToken       = "SECRETSECRETSECRETSECRET23"
	sharedLineupPath = "/shared/lineups/" + shareToken
	sharedSetPath    = "/shared/sets/" + shareToken
)

var sharedMedia = "/media/" + mediaID.String()

func (f *fakeLineups) share(owner, id uuid.UUID) (string, error) {
	f.owner, f.id = owner, id
	return f.shareToken, f.err
}

func (f *fakeLineups) LineupShare(_ context.Context, owner, id uuid.UUID) (string, error) {
	return f.share(owner, id)
}

func (f *fakeLineups) ShareLineup(_ context.Context, owner, id uuid.UUID) (string, error) {
	return f.share(owner, id)
}

func (f *fakeLineups) UnshareLineup(_ context.Context, owner, id uuid.UUID) error {
	_, err := f.share(owner, id)
	return err
}

func (f *fakeLineups) SetShare(_ context.Context, owner, id uuid.UUID) (string, error) {
	return f.share(owner, id)
}

func (f *fakeLineups) ShareSet(_ context.Context, owner, id uuid.UUID) (string, error) {
	return f.share(owner, id)
}

func (f *fakeLineups) UnshareSet(_ context.Context, owner, id uuid.UUID) error {
	_, err := f.share(owner, id)
	return err
}

func (f *fakeLineups) SharedLineup(_ context.Context, token string) (string, lineups.Lineup, error) {
	f.token = token
	return "bobby", testLineup, f.err
}

func (f *fakeLineups) SharedSet(_ context.Context, token string) (string, lineups.Set, []lineups.Lineup, error) {
	f.token = token
	return "bobby", testSet, []lineups.Lineup{testLineup}, f.err
}

func (f *fakeLineups) SharedLineupMedia(_ context.Context, token string, media uuid.UUID) ([]byte, error) {
	f.token, f.media = token, media
	return []byte("webp of a lineup"), f.err
}

func (f *fakeLineups) SharedSetMedia(_ context.Context, token string, media uuid.UUID) ([]byte, error) {
	f.token, f.media = token, media
	return []byte("webp of a set"), f.err
}

func TestTheOwnerSharesAndUnshares(t *testing.T) {
	for path, id := range map[string]uuid.UUID{lineupPath: lineupID, setPath: setID} {
		for _, tc := range []struct {
			method, token string
			status        int
			answer        string
		}{
			{http.MethodGet, shareToken, http.StatusOK, `{"token":"` + shareToken + `"}`},
			{http.MethodGet, "", http.StatusOK, `{}`},
			{http.MethodPut, shareToken, http.StatusOK, `{"token":"` + shareToken + `"}`},
			{http.MethodDelete, "", http.StatusNoContent, ""},
		} {
			f := &fakeLineups{shareToken: tc.token}
			rec := send(newLineupServer(f, &fakeAuth{}), tc.method, path+"/share", "", true)

			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != tc.answer {
				t.Errorf("%s %s = %d %s, want %d %s", tc.method, path, rec.Code, rec.Body, tc.status, tc.answer)
			}
			if f.owner != testUser.ID || f.id != id {
				t.Errorf("%s %s: the service got owner %v and id %v", tc.method, path, f.owner, f.id)
			}
		}
	}
}

func TestReadingSharedContent(t *testing.T) {
	var got struct {
		Owner   string
		Lineup  json.RawMessage
		Set     json.RawMessage
		Lineups []json.RawMessage
	}

	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, sharedLineupPath, "", true)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Owner != "bobby" || f.token != shareToken {
		t.Fatalf("lineup = %d %s for the token %q", rec.Code, rec.Body, f.token)
	}
	checkTestLineup(t, got.Lineup)

	f = &fakeLineups{}
	rec = send(newLineupServer(f, &fakeAuth{}), http.MethodGet, sharedSetPath, "", true)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Owner != "bobby" ||
		string(got.Set) != setJSON || len(got.Lineups) != 1 || f.token != shareToken {
		t.Fatalf("set = %d %s for the token %q", rec.Code, rec.Body, f.token)
	}
	checkTestLineup(t, got.Lineups[0])
}

func TestSharedImagesAreNotCached(t *testing.T) {
	for path, body := range map[string]string{sharedLineupPath: "webp of a lineup", sharedSetPath: "webp of a set"} {
		f := &fakeLineups{}
		rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, path+sharedMedia, "", true)

		if rec.Code != http.StatusOK || rec.Body.String() != body || rec.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("%s = %d %q %v", path, rec.Code, rec.Body, rec.Header())
		}
		if f.token != shareToken || f.media != mediaID {
			t.Errorf("%s: the service got %q and %v", path, f.token, f.media)
		}
	}
}
