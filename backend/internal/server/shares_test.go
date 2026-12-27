package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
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

var (
	sharedMedia = "/media/" + mediaID.String()
	testShare   = lineups.Share{Owner: "bobby", LibraryID: uuid.NullUUID{UUID: copyID, Valid: true}}
	copyID      = uuid.MustParse("88888888-8888-8888-8888-888888888888")
)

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

func (f *fakeLineups) SharedLineup(_ context.Context, viewer uuid.UUID, token string) (lineups.Share, lineups.Lineup, error) {
	f.owner, f.token = viewer, token
	if f.notCopied {
		return lineups.Share{Owner: "bobby"}, testLineup, f.err
	}
	return testShare, testLineup, f.err
}

func (f *fakeLineups) SharedSet(_ context.Context, viewer uuid.UUID, token string) (lineups.Share, lineups.Set, []lineups.Lineup, error) {
	f.owner, f.token = viewer, token
	if f.notCopied {
		return lineups.Share{Owner: "bobby"}, testSet, []lineups.Lineup{testLineup}, f.err
	}
	return testShare, testSet, []lineups.Lineup{testLineup}, f.err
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
		Owner, LibraryID string
		Lineup           json.RawMessage
		Set              json.RawMessage
		Lineups          []json.RawMessage
	}

	f := &fakeLineups{}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, sharedLineupPath, "", true)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Owner != "bobby" || got.LibraryID != copyID.String() || f.owner != testUser.ID || f.token != shareToken {
		t.Fatalf("lineup = %d %s for the token %q", rec.Code, rec.Body, f.token)
	}
	checkTestLineup(t, got.Lineup)

	f = &fakeLineups{}
	rec = send(newLineupServer(f, &fakeAuth{}), http.MethodGet, sharedSetPath, "", true)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got.Owner != "bobby" || got.LibraryID != copyID.String() || f.owner != testUser.ID ||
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

func (f *fakeLineups) CopySharedLineup(_ context.Context, user uuid.UUID, token string) (uuid.UUID, bool, error) {
	f.owner, f.token = user, token
	return lineupID, f.created, f.err
}

func (f *fakeLineups) CopySharedSet(_ context.Context, user uuid.UUID, token string) (uuid.UUID, bool, error) {
	f.owner, f.token = user, token
	return setID, f.created, f.err
}

func TestCopyingSharedContent(t *testing.T) {
	for path, id := range map[string]uuid.UUID{sharedLineupPath: lineupID, sharedSetPath: setID} {
		for status, created := range map[int]bool{http.StatusCreated: true, http.StatusOK: false} {
			f := &fakeLineups{created: created}
			rec := send(newLineupServer(f, &fakeAuth{}), http.MethodPost, path+"/copy", "", true)

			if rec.Code != status || strings.TrimSpace(rec.Body.String()) != `{"id":"`+id.String()+`"}` {
				t.Errorf("%s = %d %s, want %d and the id", path, rec.Code, rec.Body, status)
			}
			if f.owner != testUser.ID || f.token != shareToken {
				t.Errorf("%s: the service got %v and %q", path, f.owner, f.token)
			}
		}
	}
}

func TestACopyNamesItsOrigin(t *testing.T) {
	copied := testLineup
	copied.CopiedFrom = "bobby"
	f := &fakeLineups{page: lineups.Page{Lineups: []lineups.Lineup{copied, testLineup}}}
	rec := send(newLineupServer(f, &fakeAuth{}), http.MethodGet, "/lineups", "", true)

	if strings.Count(rec.Body.String(), `"copiedFrom":"bobby"`) != 1 || strings.Count(rec.Body.String(), "copiedFrom") != 1 {
		t.Errorf("answer = %s, want an origin only for the copy", rec.Body)
	}
}

func TestSharedContentThatIsNotInTheLibrary(t *testing.T) {
	for _, path := range []string{sharedLineupPath, sharedSetPath} {
		rec := send(newLineupServer(&fakeLineups{notCopied: true}, &fakeAuth{}), http.MethodGet, path, "", true)
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "libraryId") {
			t.Errorf("%s = %d %s, want no library id", path, rec.Code, rec.Body)
		}
	}
}

func TestAFailureOfTheStorageIsLoggedWithoutTheToken(t *testing.T) {
	var log bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(before)

	h := newLineupServer(&fakeLineups{err: lineups.ErrStorage}, &fakeAuth{})
	send(h, http.MethodGet, sharedLineupPath+sharedMedia, "", true)

	if got := log.String(); !strings.Contains(got, "/shared/lineups/{token}/media") || strings.Contains(got, shareToken) {
		t.Errorf("log = %q, want the route without the token", got)
	}
}
