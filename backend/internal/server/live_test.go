package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

var (
	livePath   = stratPath + "/live"
	sketchPath = livePath + "/sketches"
	viewBody   = `{"phase":"` + stratID.String() + `","guestsDraw":true}`
	sketchBody = `{"phase":"` + stratID.String() + `","points":[{"x":1,"y":2,"layer":"default"},{"x":3,"y":4,"layer":"default"}]}`

	liveEndpoints = []endpoint{
		{"watch", http.MethodGet, livePath, ""},
		{"present", http.MethodPut, livePath, viewBody},
		{"end", http.MethodDelete, livePath, ""},
		{"sketch", http.MethodPost, sketchPath, sketchBody},
		{"clear", http.MethodDelete, sketchPath, ""},
	}
)

// expiringAuth knows the user until the session expires.
type expiringAuth struct {
	fakeAuth
	expired atomic.Bool
}

func (a *expiringAuth) Authenticate(context.Context, string) (auth.User, error) {
	if a.expired.Load() {
		return auth.User{}, auth.ErrUnauthenticated
	}
	return testUser, nil
}

func (a *expiringAuth) CheckSession(ctx context.Context, token string) (auth.User, error) {
	return a.Authenticate(ctx, token)
}

func liveServer(a server.Auth, s *fakeStrats, hub *live.Hub) http.Handler {
	return server.New(fakePinger{}, a, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, s, &fakeUsage{}, &fakeNews{}, hub, server.Options{})
}

func TestLiveErrors(t *testing.T) {
	for _, e := range liveEndpoints {
		for _, tt := range []struct {
			name    string
			auth    fakeAuth
			err     error
			session bool
			status  int
			code    string
		}{
			{"no session", fakeAuth{}, nil, false, http.StatusUnauthorized, "unauthenticated"},
			{"unknown strat", fakeAuth{}, strats.ErrNotFound, true, http.StatusNotFound, "not_found"},
			{"broken", fakeAuth{}, errors.New("down"), true, http.StatusInternalServerError, "internal_error"},
		} {
			t.Run(e.name+" "+tt.name, func(t *testing.T) {
				rec := send(liveServer(&tt.auth, &fakeStrats{err: tt.err}, live.NewHub()), e.method, e.path, e.body, tt.session)
				if rec.Code != tt.status || errorCode(t, rec) != tt.code {
					t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
				}
			})
		}
	}
}

func TestOnlyTheOwnerPresents(t *testing.T) {
	hub := live.NewHub()
	guest := liveServer(&fakeAuth{}, &fakeStrats{foreign: true}, hub)
	admin := liveServer(&fakeAuth{user: testAdmin}, &fakeStrats{foreign: true, admin: true}, hub)
	owner := liveServer(&fakeAuth{}, &fakeStrats{}, hub)
	want := func(h http.Handler, method, path, body string, status int, code string) {
		t.Helper()
		rec := send(h, method, path, body, true)
		if rec.Code != status || (code != "" && errorCode(t, rec) != code) {
			t.Fatalf("%s %s = %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
	}
	isLive := func() bool {
		var strat struct{ Strat struct{ Live bool } }
		if err := json.Unmarshal(send(guest, http.MethodGet, stratPath, "", true).Body.Bytes(), &strat); err != nil {
			t.Fatal(err)
		}
		return strat.Strat.Live
	}

	want(owner, http.MethodPost, sketchPath, sketchBody, http.StatusNotFound, "not_live")
	want(owner, http.MethodDelete, sketchPath, "", http.StatusNotFound, "not_live")
	want(guest, http.MethodPut, livePath, viewBody, http.StatusForbidden, "forbidden")
	want(guest, http.MethodDelete, livePath, "", http.StatusForbidden, "forbidden")
	want(admin, http.MethodPut, livePath, viewBody, http.StatusForbidden, "forbidden")
	want(admin, http.MethodDelete, livePath, "", http.StatusForbidden, "forbidden")
	if isLive() {
		t.Fatal("the strat is live")
	}

	want(owner, http.MethodPut, livePath, strings.Replace(viewBody, "true", "false", 1), http.StatusNoContent, "")
	if !isLive() {
		t.Fatal("the strat is not live")
	}
	want(guest, http.MethodPost, sketchPath, sketchBody, http.StatusForbidden, "forbidden")
	want(owner, http.MethodPost, sketchPath, `{"phase":"`+stratID.String()+`","points":[]}`, http.StatusBadRequest, "invalid_input")
	want(owner, http.MethodPut, livePath, viewBody, http.StatusNoContent, "")
	want(guest, http.MethodPost, sketchPath, sketchBody, http.StatusNoContent, "")
	want(guest, http.MethodDelete, sketchPath, "", http.StatusNoContent, "")
	want(owner, http.MethodDelete, livePath, "", http.StatusNoContent, "")

	want(owner, http.MethodPut, livePath, viewBody, http.StatusNoContent, "")
	want(owner, http.MethodDelete, stratPath, "", http.StatusNoContent, "")
	if isLive() {
		t.Fatal("a deleted strat is live")
	}
}

// lockedRecorder can be read while the handler still writes.
type lockedRecorder struct {
	*httptest.ResponseRecorder
	mu sync.Mutex
}

func (r *lockedRecorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ResponseRecorder.Write(p)
}

func (r *lockedRecorder) body() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Body.String()
}

// watch follows the strat in the background and returns what was sent so far, and a function
// that closes the connection and waits for the end of the request.
func watch(t *testing.T, h http.Handler) (sent func() string, leave func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, livePath, nil)
	req.AddCookie(&http.Cookie{Name: "granata_session", Value: "session-token"}) //nolint:gosec // a request cookie carries no attributes
	rec := &lockedRecorder{ResponseRecorder: httptest.NewRecorder()}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(rec, req)
	}()
	var read int
	sent = func() string {
		synctest.Wait()
		all := rec.body()
		part := all[read:]
		read = len(all)
		return part
	}
	return sent, func() { cancel(); <-done }
}

func TestLiveEvents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := live.NewHub()
		h := liveServer(&expiringAuth{}, &fakeStrats{}, hub)
		send(h, http.MethodPut, livePath, viewBody, true)
		sent, leave := watch(t, h)
		defer leave()

		state := func(version, sketches string) string {
			return `data: {"guestsDraw":true,"phase":"` + stratID.String() + `","sketches":[` + sketches + `],"version":` + version + `,"viewers":[]}` + "\n\n"
		}
		if got, want := sent(), state("3", ""); got != want {
			t.Fatalf("first event = %q, want %q", got, want)
		}
		time.Sleep(15 * time.Second)
		if got := sent(); got != ":\n\n" {
			t.Fatalf("after 15 seconds = %q, want a comment", got)
		}

		send(h, http.MethodPost, sketchPath, sketchBody, true)
		got := sent()
		data, _ := strings.CutPrefix(got, "data: ")
		var session any
		if err := json.Unmarshal([]byte(data), &session); err != nil {
			t.Fatalf("event %q: %v", got, err)
		}
		if err := loadSpec(t).Components.Schemas["LiveSession"].Value.VisitJSON(session); err != nil {
			t.Fatalf("event does not match the contract: %v", err)
		}
		if !strings.Contains(got, `"author":"alice"`) || !strings.Contains(got, `"mine":true`) || !strings.Contains(got, `"points":[{"layer":"default","x":1,"y":2},`) {
			t.Fatalf("event = %q", got)
		}

		send(h, http.MethodPut, stratPath, stratBody, true)
		if got := sent(); !strings.Contains(got, `"version":3`) {
			t.Fatalf("event after a change of the strat = %q", got)
		}
		send(h, http.MethodDelete, livePath, "", true)
		if got := sent(); got != "event: end\ndata: {}\n\n" {
			t.Fatalf("event after the end = %q", got)
		}
	})
}

func TestLiveEventsHeaders(t *testing.T) {
	rec := send(liveServer(&fakeAuth{}, &fakeStrats{}, live.NewHub()), http.MethodGet, livePath, "", true)
	for name, want := range map[string]string{
		"Content-Type": "text/event-stream", "Cache-Control": "no-cache, no-transform", "X-Accel-Buffering": "no",
	} {
		if got := rec.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := rec.Body.String(); got != "event: end\ndata: {}\n\n" {
		t.Errorf("body = %q", got)
	}
}

func TestLiveEventsStopAfterTheLogout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &expiringAuth{}
		hub := live.NewHub()
		hub.Present(stratID, 1, uuid.New(), false)
		sent, leave := watch(t, liveServer(a, &fakeStrats{}, hub))
		defer leave()
		sent()
		a.expired.Store(true)
		time.Sleep(time.Minute)
		if got := sent(); got != "" {
			t.Fatalf("sent %q after the logout", got)
		}
		hub.End(stratID)
	})
}

func TestLiveEventsStopWithTheConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := live.NewHub()
		hub.Present(stratID, 1, uuid.New(), false)
		sent, leave := watch(t, liveServer(&fakeAuth{}, &fakeStrats{}, hub))
		sent()
		leave()
		if got := sent(); got != "" {
			t.Fatalf("sent %q after the visitor left", got)
		}
		hub.End(stratID)
	})
}

// An open page alone must not keep the visit of a user going.
func TestLiveEventsAreNotActivityOfTheUser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &fakeAuth{}
		hub := live.NewHub()
		hub.Present(stratID, 1, uuid.New(), false)
		_, leave := watch(t, liveServer(a, &fakeStrats{}, hub))
		time.Sleep(time.Minute)
		leave()
		if len(a.authenticate) != 0 || len(a.checked) < 4 || a.checked[0] != "session-token" {
			t.Errorf("authenticated %q and checked %q, want only checks", a.authenticate, a.checked)
		}
		hub.End(stratID)
	})
}
