package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

var (
	testUser    = auth.User{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Username: "alice"}
	testAdmin   = auth.User{ID: testUser.ID, Username: "alice", Admin: true}
	testExpires = time.Date(2031, 1, 2, 3, 4, 5, 0, time.UTC)
)

// fakeAuth answers with fixed values and records what it was asked.
type fakeAuth struct {
	registerErr, loginErr, logoutErr, authenticateErr, inviteErr error
	// err is for everything around accounts, invitations and password links.
	err error
	// user is who has the session, testUser by default.
	user auth.User

	id        uuid.UUID
	change    auth.AccountChange
	recipient uuid.NullUUID
	token     string
	password  string

	loggedOut    []string
	authenticate []string
	checked      []string
	inviter      uuid.NullUUID
	client       string
}

func (f *fakeAuth) Register(_ context.Context, client, _, _, _ string) (auth.User, auth.Session, error) {
	f.client = client
	return testUser, auth.Session{Token: "session-token", ExpiresAt: testExpires}, f.registerErr
}

func (f *fakeAuth) Login(_ context.Context, client, _, _ string) (auth.User, auth.Session, error) {
	f.client = client
	return testUser, auth.Session{Token: "session-token", ExpiresAt: testExpires}, f.loginErr
}

func (f *fakeAuth) Logout(_ context.Context, token string) error {
	f.loggedOut = append(f.loggedOut, token)
	return f.logoutErr
}

func (f *fakeAuth) Authenticate(_ context.Context, token string) (auth.User, error) {
	f.authenticate = append(f.authenticate, token)
	if f.user != (auth.User{}) {
		return f.user, f.authenticateErr
	}
	return testUser, f.authenticateErr
}

func (f *fakeAuth) CheckSession(_ context.Context, token string) (auth.User, error) {
	f.checked = append(f.checked, token)
	if token == "" {
		return auth.User{}, auth.ErrUnauthenticated
	}
	return testUser, f.authenticateErr
}

func (f *fakeAuth) CreateInvitation(_ context.Context, by uuid.NullUUID) (auth.Invitation, error) {
	f.inviter = by
	return auth.Invitation{Code: "invitation-code", ExpiresAt: testExpires}, f.inviteErr
}

const credentials = `{"username":"alice","password":"a perfectly fine password","invitationCode":"code"}`

func send(h http.Handler, method, path, body string, withSession bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	switch { // the uploads are the only operations that take no JSON
	case strings.HasSuffix(path, "/media"):
		req.Header.Set("Content-Type", "image/png")
	case strings.Contains(path, "/parts"):
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	if withSession {
		req.AddCookie(&http.Cookie{Name: "granata_session", Value: "session-token"}) //nolint:gosec // a request cookie carries no attributes
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var e struct{ Code string }
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body %q is not an error: %v", rec.Body.String(), err)
	}
	return e.Code
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"creates the account", nil, http.StatusCreated, ""},
		{"invalid input", auth.ErrInvalidInput, http.StatusBadRequest, "invalid_input"},
		{"invalid invitation", auth.ErrInvalidInvitation, http.StatusForbidden, "invalid_invitation"},
		{"username taken", auth.ErrUsernameTaken, http.StatusConflict, "username_taken"},
		{"unexpected failure", errors.New("boom"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := server.New(fakePinger{}, &fakeAuth{registerErr: tt.err}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
			rec := send(h, http.MethodPost, "/auth/register", credentials, false)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantCode != "" {
				if got := errorCode(t, rec); got != tt.wantCode {
					t.Errorf("code = %q, want %q", got, tt.wantCode)
				}
				if rec.Header().Get("Set-Cookie") != "" {
					t.Error("a failed registration must not set a cookie")
				}
				return
			}
			var user struct{ Id, Username string }
			if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil || user.Username != "alice" || user.Id != testUser.ID.String() {
				t.Errorf("body = %s, want the user", rec.Body)
			}
			if len(rec.Result().Cookies()) != 1 {
				t.Errorf("Set-Cookie = %q, want the session cookie", rec.Header().Values("Set-Cookie"))
			}
		})
	}

	t.Run("malformed body", func(t *testing.T) {
		h := server.New(fakePinger{}, &fakeAuth{}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
		rec := send(h, http.MethodPost, "/auth/register", "{", false)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_request" {
			t.Errorf("answer = %d %s, want 400 invalid_request", rec.Code, rec.Body)
		}
	})
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"logs in", nil, http.StatusOK, ""},
		{"wrong credentials", auth.ErrInvalidCredentials, http.StatusUnauthorized, "invalid_credentials"},
		{"unexpected failure", errors.New("boom"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := server.New(fakePinger{}, &fakeAuth{loginErr: tt.err}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
			rec := send(h, http.MethodPost, "/auth/login", `{"username":"alice","password":"x"}`, false)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantCode != "" && errorCode(t, rec) != tt.wantCode {
				t.Errorf("code = %q, want %q", errorCode(t, rec), tt.wantCode)
			}
			if tt.wantCode == "" && len(rec.Result().Cookies()) != 1 {
				t.Error("login must set the session cookie")
			}
		})
	}
}

func TestTooManyAttempts(t *testing.T) {
	for wait, want := range map[time.Duration][2]string{
		15 * time.Minute:        {"900", "Too many failed attempts. Try again in 15 minutes."},
		61 * time.Second:        {"61", "Too many failed attempts. Try again in 2 minutes."},
		1500 * time.Millisecond: {"2", "Too many failed attempts. Try again in 1 minute."},
	} {
		blocked := &auth.TooManyAttemptsError{RetryAfter: wait}
		h := server.New(fakePinger{}, &fakeAuth{loginErr: blocked, registerErr: blocked}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
		for _, path := range []string{"/auth/login", "/auth/register"} {
			rec := send(h, http.MethodPost, path, `{"username":"alice","password":"x","invitationCode":"y"}`, false)

			if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != "too_many_attempts" || !strings.Contains(rec.Body.String(), want[1]) {
				t.Errorf("%s after %v = %d %s, want 429 with %q", path, wait, rec.Code, rec.Body, want[1])
			}
			if got := rec.Header().Get("Retry-After"); got != want[0] {
				t.Errorf("%s: Retry-After = %q, want %q", path, got, want[0])
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Errorf("%s: a refused attempt must not set a cookie", path)
			}
		}
	}
}

func TestLogout(t *testing.T) {
	t.Run("ends the session and clears the cookie", func(t *testing.T) {
		f := &fakeAuth{}
		rec := send(server.New(fakePinger{}, f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodPost, "/auth/logout", "", true)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
		if len(f.loggedOut) != 1 || f.loggedOut[0] != "session-token" {
			t.Errorf("Logout was called with %v, want the cookie value", f.loggedOut)
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 || cookies[0].MaxAge >= 0 || cookies[0].Value != "" {
			t.Errorf("cookie = %+v, want it cleared", cookies)
		}
	})

	t.Run("succeeds without a session", func(t *testing.T) {
		f := &fakeAuth{}
		rec := send(server.New(fakePinger{}, f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodPost, "/auth/logout", "", false)
		if rec.Code != http.StatusNoContent || len(f.loggedOut) != 0 {
			t.Errorf("status = %d, Logout calls = %v, want 204 and none", rec.Code, f.loggedOut)
		}
	})

	t.Run("unexpected failure", func(t *testing.T) {
		rec := send(server.New(fakePinger{}, &fakeAuth{logoutErr: errors.New("boom")}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodPost, "/auth/logout", "", true)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}

func TestCurrentUser(t *testing.T) {
	tests := []struct {
		name        string
		session     bool
		err         error
		wantStatus  int
		wantCode    string
		wantChecked bool
	}{
		{"logged in", true, nil, http.StatusOK, "", true},
		{"no cookie", false, nil, http.StatusUnauthorized, "unauthenticated", false},
		{"unknown session", true, auth.ErrUnauthenticated, http.StatusUnauthorized, "unauthenticated", true},
		{"unexpected failure", true, errors.New("boom"), http.StatusInternalServerError, "internal_error", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeAuth{authenticateErr: tt.err}
			rec := send(server.New(fakePinger{}, f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodGet, "/auth/me", "", tt.session)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantCode != "" && errorCode(t, rec) != tt.wantCode {
				t.Errorf("code = %q, want %q", errorCode(t, rec), tt.wantCode)
			}
			if (len(f.authenticate) == 1) != tt.wantChecked {
				t.Errorf("Authenticate calls = %v, want checked = %v", f.authenticate, tt.wantChecked)
			}
		})
	}
}

func TestCreateInvitation(t *testing.T) {
	t.Run("creates an invitation for the logged-in user", func(t *testing.T) {
		f := &fakeAuth{}
		rec := send(server.New(fakePinger{}, f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodPost, "/invitations", "", true)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (%s)", rec.Code, rec.Body)
		}
		var inv struct {
			Code      string
			ExpiresAt time.Time
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &inv); err != nil || inv.Code != "invitation-code" || !inv.ExpiresAt.Equal(testExpires) {
			t.Errorf("body = %s, want the invitation", rec.Body)
		}
		if !f.inviter.Valid || f.inviter.UUID != testUser.ID {
			t.Errorf("created by %v, want the logged-in user", f.inviter)
		}
	})

	tests := []struct {
		name       string
		session    bool
		f          *fakeAuth
		wantStatus int
	}{
		{"no cookie", false, &fakeAuth{}, http.StatusUnauthorized},
		{"unknown session", true, &fakeAuth{authenticateErr: auth.ErrUnauthenticated}, http.StatusUnauthorized},
		{"session check fails", true, &fakeAuth{authenticateErr: errors.New("boom")}, http.StatusInternalServerError},
		{"creating fails", true, &fakeAuth{inviteErr: errors.New("boom")}, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(server.New(fakePinger{}, tt.f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{}), http.MethodPost, "/invitations", "", tt.session)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	for _, secure := range []bool{true, false} {
		t.Run("secure="+map[bool]string{true: "true", false: "false"}[secure], func(t *testing.T) {
			h := server.New(fakePinger{}, &fakeAuth{}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{CookieSecure: secure})

			set := send(h, http.MethodPost, "/auth/login", `{"username":"alice","password":"x"}`, false).Result().Cookies()
			cleared := send(h, http.MethodPost, "/auth/logout", "", true).Result().Cookies()

			if len(set) != 1 || len(cleared) != 1 {
				t.Fatalf("cookies = %v and %v, want one each", set, cleared)
			}
			for name, c := range map[string]*http.Cookie{"session": set[0], "cleared": cleared[0]} {
				if c.Name != "granata_session" || c.Path != "/" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure != secure {
					t.Errorf("%s cookie = %+v, want HttpOnly, SameSite=Lax, Path=/, Secure=%v", name, c, secure)
				}
			}
			if set[0].Value != "session-token" || !set[0].Expires.Equal(testExpires) {
				t.Errorf("session cookie = %+v, want the token and its expiry", set[0])
			}
		})
	}
}
