package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/usage"
)

var (
	adminID        = uuid.MustParse("99999999-9999-9999-9999-999999999999")
	recipientID    = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	accountPath    = "/admin/users/" + adminID.String()
	invitationPath = "/admin/invitations/" + adminID.String()
	anyDemoPath    = "/admin/demos/" + adminID.String()
	poolMapPath    = "/admin/maps/" + adminID.String()
	tagPath        = "/admin/tags/" + adminID.String()
	leftFiles      = []string{"a.webp"}
	resetBody      = `{"token":"secret","password":"a perfectly fine password"}`
)

func (f *fakeAuth) ResetPassword(_ context.Context, client, token, password string) (uuid.UUID, error) {
	f.client, f.token, f.password = client, token, password
	return testUser.ID, f.err
}

func (f *fakeAuth) Accounts(context.Context) ([]auth.Account, error) {
	return []auth.Account{
		{ID: adminID, Username: "bobby", Blocked: true, CreatedAt: lineupMadeAt, InvitedBy: "alice", Lineups: 3, Sets: 2, Strats: 1},
		{ID: testUser.ID, Username: "alice", Admin: true, CreatedAt: lineupMadeAt},
	}, f.err
}

func (f *fakeAuth) ChangeAccount(_ context.Context, id uuid.UUID, change auth.AccountChange) error {
	f.id, f.change = id, change
	return f.err
}

func (f *fakeAuth) DeleteAccount(_ context.Context, id uuid.UUID, recipient uuid.NullUUID) (auth.Leftovers, error) {
	f.id, f.recipient = id, recipient
	return auth.Leftovers{Files: leftFiles, Strats: []uuid.UUID{stratID}}, f.err
}

func (f *fakeAuth) CreatePasswordReset(_ context.Context, user uuid.UUID) (auth.PasswordReset, error) {
	f.id = user
	return auth.PasswordReset{Token: "secret", ExpiresAt: testExpires}, f.err
}

func (f *fakeAuth) Invitations(context.Context) ([]auth.IssuedInvitation, error) {
	return []auth.IssuedInvitation{
		{ID: adminID, Status: auth.InvitationUsed, CreatedBy: "alice", UsedBy: "bobby", CreatedAt: lineupMadeAt, ExpiresAt: testExpires},
		{ID: adminID, Status: auth.InvitationOpen, CreatedAt: lineupMadeAt, ExpiresAt: testExpires},
	}, f.err
}

func (f *fakeAuth) RevokeInvitation(_ context.Context, id uuid.UUID) error {
	f.id = id
	return f.err
}

func (f *fakeMaps) Pool(context.Context) ([]maps.PoolEntry, error) {
	return []maps.PoolEntry{{ID: adminID, Slug: "train", Name: "Train", Active: true}}, f.listErr
}

func (f *fakeMaps) SetActive(_ context.Context, id uuid.UUID, active bool) error {
	f.id, f.active = id, active
	return f.getErr
}

func (f *fakeDemos) ListAll(context.Context) ([]demos.OwnedImport, error) {
	return []demos.OwnedImport{{Import: testDemo, Owner: "bobby"}}, f.err
}

func (f *fakeDemos) DeleteAny(_ context.Context, id uuid.UUID) error {
	f.id = id
	return f.err
}

func (f *fakeLineups) RemoveFiles(_ context.Context, names []string) { f.removed = names }

func (f *fakeLineups) AllTags(context.Context) ([]lineups.TagUsage, error) {
	return []lineups.TagUsage{{ID: adminID, Name: "exec", Lineups: 4}}, f.err
}

func (f *fakeLineups) RenameTag(_ context.Context, id uuid.UUID, name string, merge bool) error {
	f.id, f.tags, f.merge = id, []string{name}, merge
	return f.err
}

func (f *fakeLineups) DeleteTag(_ context.Context, id uuid.UUID) error {
	f.id = id
	return f.err
}

// fakeUsage answers with fixed sizes.
type fakeUsage struct{ err error }

func (f *fakeUsage) Measure(context.Context) (usage.Usage, error) {
	return usage.Usage{Screenshots: new(int64(1)), Demos: 2, Database: 3}, f.err
}

// adminFakes are the services behind the operations of the admins.
type adminFakes struct {
	auth    fakeAuth
	maps    fakeMaps
	lineups fakeLineups
	demos   fakeDemos
	usage   fakeUsage
	hub     *live.Hub
}

// newAdminFakes has an admin logged in, and every service fails with err.
func newAdminFakes(err error) *adminFakes {
	return &adminFakes{
		auth: fakeAuth{user: testAdmin, err: err}, maps: fakeMaps{listErr: err, getErr: err}, lineups: fakeLineups{err: err},
		demos: fakeDemos{err: err}, usage: fakeUsage{err: err}, hub: live.NewHub(),
	}
}

func (f *adminFakes) send(method, path, body string) *httptest.ResponseRecorder {
	h := server.New(fakePinger{}, &f.auth, &f.maps, &f.lineups, &f.demos, &fakeStrats{}, &f.usage, &fakeNews{}, f.hub, server.Options{})
	return send(h, method, path, body, true)
}

type adminOperation struct {
	name, method, path, body string
	status                   int
	answer                   string // the body, if there is one
	failures                 map[error]failure
}

type failure struct {
	status int
	code   string
}

var (
	accountID       = adminID.String()
	adminOperations = []adminOperation{
		{"list accounts", http.MethodGet, "/admin/users", "", 200, `[{"admin":false,"blocked":true,"createdAt":"2031-02-03T04:05:06Z","id":"` + accountID +
			`","invitedBy":"alice","lineups":3,"sets":2,"strats":1,"username":"bobby"},{"admin":true,"blocked":false,"createdAt":"2031-02-03T04:05:06Z","id":"` +
			testUser.ID.String() + `","lineups":0,"sets":0,"strats":0,"username":"alice"}]`, nil},
		{"change an account", http.MethodPatch, accountPath, `{"blocked":true}`, 204, "", map[error]failure{
			auth.ErrInvalidInput: {400, "invalid_input"}, auth.ErrNotFound: {404, "not_found"},
			auth.ErrUsernameTaken: {409, "username_taken"}, auth.ErrLastAdmin: {409, "last_admin"},
		}},
		{"delete an account", http.MethodDelete, accountPath + "?content=delete", "", 204, "", map[error]failure{
			auth.ErrInvalidRecipient: {400, "invalid_recipient"}, auth.ErrNotFound: {404, "not_found"}, auth.ErrLastAdmin: {409, "last_admin"},
		}},
		{"create a password link", http.MethodPost, accountPath + "/password-reset", "", 201, `{"expiresAt":"2031-01-02T03:04:05Z","token":"secret"}`, map[error]failure{
			auth.ErrNotFound: {404, "not_found"},
		}},
		{"list invitations", http.MethodGet, "/admin/invitations", "", 200, `[{"createdAt":"2031-02-03T04:05:06Z","createdBy":"alice","expiresAt":"2031-01-02T03:04:05Z","id":"` +
			accountID + `","status":"used","usedBy":"bobby"},{"createdAt":"2031-02-03T04:05:06Z","expiresAt":"2031-01-02T03:04:05Z","id":"` + accountID + `","status":"open"}]`, nil},
		{"revoke an invitation", http.MethodDelete, invitationPath, "", 204, "", map[error]failure{auth.ErrNotFound: {404, "not_found"}}},
		{"list all demos", http.MethodGet, "/admin/demos", "", 200, `[{"createdAt":"2031-02-03T04:05:06Z","fileName":"match.dem","id":"` + demoID.String() +
			`","owner":"bobby","problem":"damaged","size":100,"status":"failed"}]`, nil},
		{"delete any demo", http.MethodDelete, anyDemoPath, "", 204, "", map[error]failure{demos.ErrNotFound: {404, "not_found"}}},
		{"get the storage", http.MethodGet, "/admin/storage", "", 200, `{"database":3,"demos":2,"screenshots":1}`, nil},
		{"list the map pool", http.MethodGet, "/admin/maps", "", 200, `[{"active":true,"id":"` + accountID + `","name":"Train","slug":"train"}]`, nil},
		{"activate a map", http.MethodPut, poolMapPath, `{"active":true}`, 204, "", map[error]failure{maps.ErrNotFound: {404, "not_found"}}},
		{"list all tags", http.MethodGet, "/admin/tags", "", 200, `[{"id":"` + accountID + `","lineups":4,"name":"exec"}]`, nil},
		{"rename a tag", http.MethodPut, tagPath, `{"name":"rush","merge":true}`, 204, "", map[error]failure{
			lineups.ErrInvalidInput: {400, "invalid_input"}, lineups.ErrNotFound: {404, "not_found"}, lineups.ErrTagExists: {409, "tag_exists"},
		}},
		{"delete a tag", http.MethodDelete, tagPath, "", 204, "", map[error]failure{lineups.ErrNotFound: {404, "not_found"}}},
	}
)

func adminContractCases() []contractCase {
	var cases []contractCase
	add := func(op adminOperation, name, path string, user auth.User, session bool, err error, want int) {
		f := newAdminFakes(err)
		f.auth.user = user
		cases = append(cases, contractCase{
			name: op.name + " " + name, method: op.method, path: path, body: op.body, session: session,
			auth: f.auth, maps: f.maps, lineups: f.lineups, demos: f.demos, usage: f.usage, want: want,
		})
	}
	for _, op := range adminOperations {
		add(op, "as an admin", op.path, testAdmin, true, nil, op.status)
		add(op, "without a session", op.path, testAdmin, false, nil, 401)
		add(op, "as a user", op.path, testUser, true, nil, 403)
		if strings.Contains(op.path, accountID) {
			add(op, "with a malformed id", strings.Replace(op.path, accountID, "not-a-uuid", 1), testAdmin, true, nil, 400)
		}
		for err, want := range op.failures {
			add(op, "that is refused with "+want.code, op.path, testAdmin, true, err, want.status)
		}
	}
	blocked := &auth.TooManyAttemptsError{RetryAfter: 90}
	return append(cases,
		contractCase{name: "log in to a blocked account", method: "POST", path: "/auth/login", body: credentials, auth: fakeAuth{loginErr: auth.ErrBlocked}, want: 403},
		contractCase{name: "reset a password", method: "POST", path: "/auth/reset-password", body: resetBody, want: 204},
		contractCase{name: "reset to an invalid password", method: "POST", path: "/auth/reset-password", body: resetBody, auth: fakeAuth{err: auth.ErrInvalidInput}, want: 400},
		contractCase{name: "reset with a wrong token", method: "POST", path: "/auth/reset-password", body: resetBody, auth: fakeAuth{err: auth.ErrInvalidReset}, want: 403},
		contractCase{name: "reset after too many tokens", method: "POST", path: "/auth/reset-password", body: resetBody, auth: fakeAuth{err: blocked}, want: 429},
	)
}

func TestAdminOperations(t *testing.T) {
	for _, op := range adminOperations {
		t.Run(op.name, func(t *testing.T) {
			rec := newAdminFakes(nil).send(op.method, op.path, op.body)
			if rec.Code != op.status || strings.TrimSpace(rec.Body.String()) != op.answer {
				t.Errorf("answer = %d %s, want %d %s", rec.Code, rec.Body, op.status, op.answer)
			}
			for err, want := range op.failures {
				if rec := newAdminFakes(err).send(op.method, op.path, op.body); rec.Code != want.status || errorCode(t, rec) != want.code {
					t.Errorf("answer to %v = %d %s, want %+v", err, rec.Code, rec.Body, want)
				}
			}
			if rec := newAdminFakes(errors.New("down")).send(op.method, op.path, op.body); rec.Code != 500 || errorCode(t, rec) != "internal_error" {
				t.Errorf("answer to a failure = %d %s, want 500", rec.Code, rec.Body)
			}
		})
	}
}

// TestOnlyAdminsReachTheAdminOperations covers every operation of the specification under
// /admin, so that one that is added later cannot be open to everybody.
func TestOnlyAdminsReachTheAdminOperations(t *testing.T) {
	found := 0
	for path, item := range loadSpec(t).Paths.Map() {
		if !strings.HasPrefix(path, "/admin/") {
			continue
		}
		for method := range item.Operations() {
			found++
			path := strings.ReplaceAll(path, "{id}", accountID)
			for name, tc := range map[string]struct {
				auth    fakeAuth
				session bool
				want    failure
			}{
				"nobody":         {fakeAuth{}, false, failure{401, "unauthenticated"}},
				"an old session": {fakeAuth{user: testAdmin, authenticateErr: auth.ErrUnauthenticated}, true, failure{401, "unauthenticated"}},
				"a user":         {fakeAuth{}, true, failure{403, "forbidden"}},
				"a broken check": {fakeAuth{user: testAdmin, authenticateErr: errors.New("down")}, true, failure{500, "internal_error"}},
			} {
				h := server.New(fakePinger{}, &tc.auth, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})
				if rec := send(h, method, path, "{}", tc.session); rec.Code != tc.want.status || errorCode(t, rec) != tc.want.code {
					t.Errorf("%s %s as %s = %d %s, want %+v", method, path, name, rec.Code, rec.Body, tc.want)
				}
			}
		}
	}
	for _, path := range []string{"//admin/users", "/x/../admin/users", "/%61dmin/users", "/admin%2Fusers", "/ADMIN/users"} {
		if rec := (&adminFakes{hub: live.NewHub()}).send(http.MethodGet, path, ""); rec.Code < 300 {
			t.Errorf("GET %s as a user = %d %s, want no answer", path, rec.Code, rec.Body)
		}
	}
	if found != len(adminOperations) {
		t.Errorf("%d operations in the specification, %d in the tests", found, len(adminOperations))
	}
}

func TestChangingAnAccount(t *testing.T) {
	f := newAdminFakes(nil)
	f.send(http.MethodPatch, accountPath, `{"username":"robert","admin":true,"blocked":false}`)
	if c := f.auth.change; f.auth.id != adminID || *c.Username != "robert" || !*c.Admin || *c.Blocked {
		t.Errorf("the service got id %v, change %+v", f.auth.id, c)
	}
	f.send(http.MethodPatch, accountPath, `{}`)
	if f.auth.change != (auth.AccountChange{}) {
		t.Errorf("the service got the change %+v, want none", f.auth.change)
	}
}

func TestDeletingAnAccount(t *testing.T) {
	transfer := accountPath + "?content=transfer&recipient=" + recipientID.String()
	for path, want := range map[string]uuid.NullUUID{
		accountPath + "?content=delete": {},
		transfer:                        {UUID: recipientID, Valid: true},
	} {
		f := newAdminFakes(nil)
		f.hub.Present(stratID, 1, stratID, false)
		rec := f.send(http.MethodDelete, path, "")
		if rec.Code != http.StatusNoContent || f.auth.id != adminID || f.auth.recipient != want {
			t.Errorf("%s = %d, the service got id %v, recipient %v", path, rec.Code, f.auth.id, f.auth.recipient)
		}
		if !slices.Equal(f.lineups.removed, leftFiles) || f.hub.Active(stratID) {
			t.Errorf("removed files = %v, live = %v", f.lineups.removed, f.hub.Active(stratID))
		}
	}
	for _, query := range []string{"", "?content=else", "?content=transfer", "?content=delete&recipient=" + recipientID.String(), "?content=transfer&recipient=x"} {
		f := newAdminFakes(nil)
		if rec := f.send(http.MethodDelete, accountPath+query, ""); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_request" || f.auth.id != uuid.Nil {
			t.Errorf("DELETE with %q = %d %s, want 400 and nothing deleted", query, rec.Code, rec.Body)
		}
	}
}

// Whoever loses the access also stops seeing live strats.
func TestLosingTheAccessEndsTheLiveStreams(t *testing.T) {
	for name, tc := range map[string]struct {
		method, path, body string
		user               uuid.UUID
		ends               bool
	}{
		"blocked":      {http.MethodPatch, accountPath, `{"blocked":true}`, adminID, true},
		"unblocked":    {http.MethodPatch, accountPath, `{"blocked":false}`, adminID, false},
		"deleted":      {http.MethodDelete, accountPath + "?content=delete", "", adminID, true},
		"new password": {http.MethodPost, "/auth/reset-password", resetBody, testUser.ID, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newAdminFakes(nil)
			other := uuid.New() // not one of the strats of the account
			f.hub.Present(other, 1, other, false)
			stream := f.hub.Watch(other, live.User{ID: tc.user})
			defer stream.Close()

			f.send(tc.method, tc.path, tc.body)

			if _, err := stream.Next(t.Context()); errors.Is(err, live.ErrNotLive) != tc.ends {
				t.Errorf("Next() = %v, want an end: %v", err, tc.ends)
			}
		})
	}
}

func TestManagingMapsAndTags(t *testing.T) {
	f := newAdminFakes(nil)
	f.send(http.MethodPut, poolMapPath, `{"active":true}`)
	if f.maps.id != adminID || !f.maps.active {
		t.Errorf("the service got map %v, active %v", f.maps.id, f.maps.active)
	}
	for body, merge := range map[string]bool{`{"name":"rush"}`: false, `{"name":"rush","merge":true}`: true} {
		f.send(http.MethodPut, tagPath, body)
		if f.lineups.id != adminID || !slices.Equal(f.lineups.tags, []string{"rush"}) || f.lineups.merge != merge {
			t.Errorf("the service got tag %v, name %v, merge %v", f.lineups.id, f.lineups.tags, f.lineups.merge)
		}
	}
}

func TestResetPassword(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want failure
	}{
		"invalid password": {auth.ErrInvalidInput, failure{400, "invalid_input"}},
		"wrong token":      {auth.ErrInvalidReset, failure{403, "invalid_reset"}},
		"too many":         {&auth.TooManyAttemptsError{RetryAfter: 1}, failure{429, "too_many_attempts"}},
		"broken":           {errors.New("down"), failure{500, "internal_error"}},
	} {
		if rec := newAdminFakes(tc.err).send(http.MethodPost, "/auth/reset-password", resetBody); rec.Code != tc.want.status || errorCode(t, rec) != tc.want.code {
			t.Errorf("%s = %d %s, want %+v", name, rec.Code, rec.Body, tc.want)
		}
	}
	f := newAdminFakes(nil)
	rec := f.send(http.MethodPost, "/auth/reset-password", resetBody)
	if rec.Code != http.StatusNoContent || f.auth.token != "secret" || f.auth.password != "a perfectly fine password" || f.auth.client == "" {
		t.Errorf("answer = %d %s, the service got %+v", rec.Code, rec.Body, &f.auth)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("the user is logged in")
	}
}

func TestTheUserKnowsWhetherTheyAreAnAdmin(t *testing.T) {
	var user struct{ Admin bool }
	if err := json.Unmarshal(newAdminFakes(nil).send(http.MethodGet, "/auth/me", "").Body.Bytes(), &user); err != nil || !user.Admin {
		t.Errorf("user = %+v, %v, want an admin", user, err)
	}
}
