package server_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"

	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/imaging"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/server"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

const specPath = "../../../api/openapi.yaml"

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("spec is invalid: %v", err)
	}
	// The browser reaches the API under /api; the backend serves the bare paths.
	doc.Servers = nil
	return doc
}

// contractCase is a request, what the services answer and the status that it gets.
type contractCase struct {
	name    string
	method  string
	path    string
	body    string
	session bool
	pingErr error
	auth    fakeAuth
	maps    fakeMaps
	lineups fakeLineups
	demos   fakeDemos
	strats  fakeStrats
	usage   fakeUsage
	news    fakeNews
	live    bool
	want    int
}

// TestResponsesMatchTheContract sends requests for every operation of the
// specification, covering each documented status, and validates status, headers
// and body of the answer against it.
func TestResponsesMatchTheContract(t *testing.T) {
	doc := loadSpec(t)
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}

	openapi3filter.RegisterBodyDecoder("image/webp", openapi3filter.FileBodyDecoder)
	openapi3filter.RegisterBodyDecoder("text/event-stream", openapi3filter.FileBodyDecoder)

	boom := errors.New("down")
	tests := []contractCase{
		{name: "liveness", method: "GET", path: "/healthz", want: 200},
		{name: "readiness", method: "GET", path: "/readyz", want: 200},
		{name: "readiness without database", method: "GET", path: "/readyz", pingErr: boom, want: 503},
		{name: "register", method: "POST", path: "/auth/register", body: credentials, want: 201},
		{name: "register with invalid input", method: "POST", path: "/auth/register", body: credentials, auth: fakeAuth{registerErr: auth.ErrInvalidInput}, want: 400},
		{name: "register with a bad invitation", method: "POST", path: "/auth/register", body: credentials, auth: fakeAuth{registerErr: auth.ErrInvalidInvitation}, want: 403},
		{name: "register with a taken username", method: "POST", path: "/auth/register", body: credentials, auth: fakeAuth{registerErr: auth.ErrUsernameTaken}, want: 409},
		{name: "login", method: "POST", path: "/auth/login", body: `{"username":"alice","password":"x"}`, want: 200},
		{name: "login with wrong credentials", method: "POST", path: "/auth/login", body: `{"username":"alice","password":"x"}`, auth: fakeAuth{loginErr: auth.ErrInvalidCredentials}, want: 401},
		{name: "login after too many attempts", method: "POST", path: "/auth/login", body: `{"username":"alice","password":"x"}`, auth: fakeAuth{loginErr: &auth.TooManyAttemptsError{}}, want: 429},
		{name: "register after too many attempts", method: "POST", path: "/auth/register", body: credentials, auth: fakeAuth{registerErr: &auth.TooManyAttemptsError{}}, want: 429},
		{name: "logout", method: "POST", path: "/auth/logout", session: true, want: 204},
		{name: "current user", method: "GET", path: "/auth/me", session: true, want: 200},
		{name: "current user without session", method: "GET", path: "/auth/me", want: 401},
		{name: "create invitation", method: "POST", path: "/invitations", session: true, want: 201},
		{name: "create invitation without session", method: "POST", path: "/invitations", want: 401},
		{name: "list maps", method: "GET", path: "/maps", session: true, maps: fakeMaps{list: []maps.Map{testMap}}, want: 200},
		{name: "list maps without session", method: "GET", path: "/maps", want: 401},
		{name: "get a map", method: "GET", path: "/maps/nuke", session: true, maps: fakeMaps{get: testMap}, want: 200},
		{name: "get a map without session", method: "GET", path: "/maps/nuke", want: 401},
		{name: "get an unknown map", method: "GET", path: "/maps/atlantis", session: true, maps: fakeMaps{getErr: maps.ErrNotFound}, want: 404},
		{name: "list lineups", method: "GET", path: "/lineups", session: true, want: 200},
		{name: "list lineups with an invalid filter", method: "GET", path: "/lineups?side=x", session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "list tags", method: "GET", path: "/tags", session: true, want: 200},
		{name: "list tags without session", method: "GET", path: "/tags", want: 401},
		{name: "list lineups without session", method: "GET", path: "/lineups", want: 401},
		{name: "list the news", method: "GET", path: "/news", session: true, news: fakeNews{news: testNews}, want: 200},
		{name: "list the news without session", method: "GET", path: "/news", want: 401},
		{name: "list sets", method: "GET", path: "/sets", session: true, want: 200},
		{name: "list sets without session", method: "GET", path: "/sets", want: 401},
		{name: "create a set", method: "POST", path: "/sets", body: newSetBody, session: true, want: 201},
		{name: "create a set with invalid data", method: "POST", path: "/sets", body: newSetBody, session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "create a set without session", method: "POST", path: "/sets", body: newSetBody, want: 401},
		{name: "get a set", method: "GET", path: setPath, session: true, want: 200},
		{name: "get a set with a malformed id", method: "GET", path: "/sets/not-a-uuid", session: true, want: 400},
		{name: "get a set without session", method: "GET", path: setPath, want: 401},
		{name: "get an unknown set", method: "GET", path: setPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "replace a set", method: "PUT", path: setPath, body: setBody, session: true, want: 200},
		{name: "replace a set with invalid data", method: "PUT", path: setPath, body: setBody, session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "replace a set with a malformed id", method: "PUT", path: "/sets/not-a-uuid", body: setBody, session: true, want: 400},
		{name: "replace a set without session", method: "PUT", path: setPath, body: setBody, want: 401},
		{name: "replace an unknown set", method: "PUT", path: setPath, body: setBody, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "delete a set", method: "DELETE", path: setPath, session: true, want: 204},
		{name: "delete a set with a malformed id", method: "DELETE", path: "/sets/not-a-uuid", session: true, want: 400},
		{name: "delete a set without session", method: "DELETE", path: setPath, want: 401},
		{name: "delete an unknown set", method: "DELETE", path: setPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "sort a set", method: "PUT", path: setPath + "/lineups", body: orderBody, session: true, want: 204},
		{name: "sort a set with a wrong order", method: "PUT", path: setPath + "/lineups", body: orderBody, session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "sort a set without session", method: "PUT", path: setPath + "/lineups", body: orderBody, want: 401},
		{name: "sort an unknown set", method: "PUT", path: setPath + "/lineups", body: orderBody, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "add to a set", method: "PUT", path: setLineupPath, session: true, want: 204},
		{name: "add to a set with a malformed id", method: "PUT", path: setPath + "/lineups" + "/not-a-uuid", session: true, want: 400},
		{name: "add to a set without session", method: "PUT", path: setLineupPath, want: 401},
		{name: "add to an unknown set", method: "PUT", path: setLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "remove from a set", method: "DELETE", path: setLineupPath, session: true, want: 204},
		{name: "remove from a set with a malformed id", method: "DELETE", path: setPath + "/lineups" + "/not-a-uuid", session: true, want: 400},
		{name: "remove from a set without session", method: "DELETE", path: setLineupPath, want: 401},
		{name: "remove from an unknown set", method: "DELETE", path: setLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "replace a set as a viewer", method: "PUT", path: setPath, body: setBody, session: true, lineups: fakeLineups{err: lineups.ErrForbidden}, want: 403},
		{name: "delete the set of another member", method: "DELETE", path: setPath, session: true, lineups: fakeLineups{err: lineups.ErrForbidden}, want: 403},
		{name: "sort a set as a viewer", method: "PUT", path: setPath + "/lineups", body: orderBody, session: true, lineups: fakeLineups{err: lineups.ErrForbidden}, want: 403},
		{name: "add to a set as a viewer", method: "PUT", path: setLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrForbidden}, want: 403},
		{name: "remove from a set as a viewer", method: "DELETE", path: setLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrForbidden}, want: 403},
		{name: "add to a full set", method: "PUT", path: setLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrSetFull}, want: 409},
		{name: "create a lineup", method: "POST", path: "/lineups", body: lineupBody, session: true, want: 201},
		{name: "create a lineup with invalid data", method: "POST", path: "/lineups", body: lineupBody, session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "create several lineups", method: "POST", path: "/lineups/batch", body: "[" + lineupBody + "]", session: true, want: 201},
		{name: "create several lineups with invalid data", method: "POST", path: "/lineups/batch", body: "[" + lineupBody + "]", session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "create several lineups without session", method: "POST", path: "/lineups/batch", body: "[" + lineupBody + "]", want: 401},
		{name: "create a lineup without session", method: "POST", path: "/lineups", body: lineupBody, want: 401},
		{name: "get a lineup", method: "GET", path: lineupPath, session: true, want: 200},
		{name: "get a lineup with a malformed id", method: "GET", path: "/lineups/not-a-uuid", session: true, want: 400},
		{name: "get a lineup without session", method: "GET", path: lineupPath, want: 401},
		{name: "get an unknown lineup", method: "GET", path: lineupPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "replace a lineup", method: "PUT", path: lineupPath, body: lineupBody, session: true, want: 200},
		{name: "replace a lineup with invalid data", method: "PUT", path: lineupPath, body: lineupBody, session: true, lineups: fakeLineups{err: lineups.ErrInvalidInput}, want: 400},
		{name: "replace a lineup without session", method: "PUT", path: lineupPath, body: lineupBody, want: 401},
		{name: "move a lineup of a set to another map", method: "PUT", path: lineupPath, body: lineupBody, session: true, lineups: fakeLineups{err: lineups.ErrInSet}, want: 409},
		{name: "replace an unknown lineup", method: "PUT", path: lineupPath, body: lineupBody, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "delete a lineup", method: "DELETE", path: lineupPath, session: true, want: 204},
		{name: "delete a lineup with a malformed id", method: "DELETE", path: "/lineups/not-a-uuid", session: true, want: 400},
		{name: "delete a lineup without session", method: "DELETE", path: lineupPath, want: 401},
		{name: "delete an unknown lineup", method: "DELETE", path: lineupPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "add a screenshot", method: "POST", path: lineupPath + "/media", body: "image", session: true, want: 201},
		{name: "add a screenshot without storage", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "read a screenshot without storage", method: "GET", path: mediaPath, session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "read a screenshot of a shared lineup without storage", method: "GET", path: sharedLineupPath + sharedMedia, session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "read a screenshot of a shared set without storage", method: "GET", path: sharedSetPath + sharedMedia, session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "copy a shared lineup without storage", method: "POST", path: sharedLineupPath + "/copy", session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "copy a shared set without storage", method: "POST", path: sharedSetPath + "/copy", session: true, lineups: fakeLineups{err: lineups.ErrStorage}, want: 503},
		{name: "add a damaged screenshot", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: imaging.ErrDamaged}, want: 400},
		{name: "add a screenshot without session", method: "POST", path: lineupPath + "/media", body: "image", want: 401},
		{name: "add a screenshot to an unknown lineup", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "add one screenshot too many", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: lineups.ErrMediaLimit}, want: 409},
		{name: "add a huge screenshot", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: imaging.ErrTooLarge}, want: 413},
		{name: "add something else", method: "POST", path: lineupPath + "/media", body: "image", session: true, lineups: fakeLineups{err: imaging.ErrUnsupportedType}, want: 415},
		{name: "read a screenshot", method: "GET", path: mediaPath, session: true, want: 200},
		{name: "read a screenshot with a malformed id", method: "GET", path: lineupPath + "/media" + "/not-a-uuid", session: true, want: 400},
		{name: "read a screenshot without session", method: "GET", path: mediaPath, want: 401},
		{name: "read an unknown screenshot", method: "GET", path: mediaPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "delete a screenshot", method: "DELETE", path: mediaPath, session: true, want: 204},
		{name: "delete a screenshot with a malformed id", method: "DELETE", path: lineupPath + "/media" + "/not-a-uuid", session: true, want: 400},
		{name: "delete a screenshot without session", method: "DELETE", path: mediaPath, want: 401},
		{name: "delete an unknown screenshot", method: "DELETE", path: mediaPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "get the share of a lineup", method: "GET", path: lineupPath + "/share", session: true, want: 200},
		{name: "get the share of a lineup with a malformed id", method: "GET", path: "/lineups/not-a-uuid/share", session: true, want: 400},
		{name: "get the share of a lineup without session", method: "GET", path: lineupPath + "/share", want: 401},
		{name: "get the share of a lineup that is unknown", method: "GET", path: lineupPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "share a lineup", method: "PUT", path: lineupPath + "/share", session: true, want: 200},
		{name: "share a lineup with a malformed id", method: "PUT", path: "/lineups/not-a-uuid/share", session: true, want: 400},
		{name: "share a lineup without session", method: "PUT", path: lineupPath + "/share", want: 401},
		{name: "share a lineup that is unknown", method: "PUT", path: lineupPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "unshare a lineup", method: "DELETE", path: lineupPath + "/share", session: true, want: 204},
		{name: "unshare a lineup with a malformed id", method: "DELETE", path: "/lineups/not-a-uuid/share", session: true, want: 400},
		{name: "unshare a lineup without session", method: "DELETE", path: lineupPath + "/share", want: 401},
		{name: "unshare a lineup that is unknown", method: "DELETE", path: lineupPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "get the share of a set", method: "GET", path: setPath + "/share", session: true, want: 200},
		{name: "get the share of a set with a malformed id", method: "GET", path: "/sets/not-a-uuid/share", session: true, want: 400},
		{name: "get the share of a set without session", method: "GET", path: setPath + "/share", want: 401},
		{name: "get the share of a set that is unknown", method: "GET", path: setPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "share a set", method: "PUT", path: setPath + "/share", session: true, want: 200},
		{name: "share a set with a malformed id", method: "PUT", path: "/sets/not-a-uuid/share", session: true, want: 400},
		{name: "share a set without session", method: "PUT", path: setPath + "/share", want: 401},
		{name: "share a set that is unknown", method: "PUT", path: setPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "unshare a set", method: "DELETE", path: setPath + "/share", session: true, want: 204},
		{name: "unshare a set with a malformed id", method: "DELETE", path: "/sets/not-a-uuid/share", session: true, want: 400},
		{name: "unshare a set without session", method: "DELETE", path: setPath + "/share", want: 401},
		{name: "unshare a set that is unknown", method: "DELETE", path: setPath + "/share", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "get a shared lineup", method: "GET", path: sharedLineupPath, session: true, want: 200},
		{name: "get a shared lineup without session", method: "GET", path: sharedLineupPath, want: 401},
		{name: "get a shared lineup with a revoked link", method: "GET", path: sharedLineupPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "read a screenshot of a shared lineup", method: "GET", path: sharedLineupPath + sharedMedia, session: true, want: 200},
		{name: "read a screenshot of a shared lineup with a malformed id", method: "GET", path: sharedLineupPath + "/media/not-a-uuid", session: true, want: 400},
		{name: "read a screenshot of a shared lineup without session", method: "GET", path: sharedLineupPath + sharedMedia, want: 401},
		{name: "read a screenshot of a shared lineup with a revoked link", method: "GET", path: sharedLineupPath + sharedMedia, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "get a shared set", method: "GET", path: sharedSetPath, session: true, want: 200},
		{name: "get a shared set without session", method: "GET", path: sharedSetPath, want: 401},
		{name: "get a shared set with a revoked link", method: "GET", path: sharedSetPath, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "read a screenshot of a shared set", method: "GET", path: sharedSetPath + sharedMedia, session: true, want: 200},
		{name: "read a screenshot of a shared set with a malformed id", method: "GET", path: sharedSetPath + "/media/not-a-uuid", session: true, want: 400},
		{name: "read a screenshot of a shared set without session", method: "GET", path: sharedSetPath + sharedMedia, want: 401},
		{name: "read a screenshot of a shared set with a revoked link", method: "GET", path: sharedSetPath + sharedMedia, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "copy a shared lineup", method: "POST", path: sharedLineupPath + "/copy", session: true, lineups: fakeLineups{created: true}, want: 201},
		{name: "copy a shared lineup again", method: "POST", path: sharedLineupPath + "/copy", session: true, want: 200},
		{name: "copy a shared lineup without session", method: "POST", path: sharedLineupPath + "/copy", want: 401},
		{name: "copy a shared lineup with a revoked link", method: "POST", path: sharedLineupPath + "/copy", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "copy a shared set", method: "POST", path: sharedSetPath + "/copy", session: true, lineups: fakeLineups{created: true}, want: 201},
		{name: "copy a shared set again", method: "POST", path: sharedSetPath + "/copy", session: true, want: 200},
		{name: "copy a shared set without session", method: "POST", path: sharedSetPath + "/copy", want: 401},
		{name: "copy a shared set with a revoked link", method: "POST", path: sharedSetPath + "/copy", session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "mark a favorite", method: "PUT", path: favoritePath, body: favoriteBody, session: true, want: 204},
		{name: "mark a favorite with invalid data", method: "PUT", path: favoritePath, body: "[]", session: true, want: 400},
		{name: "mark a favorite without session", method: "PUT", path: favoritePath, body: favoriteBody, want: 401},
		{name: "mark an unknown lineup as a favorite", method: "PUT", path: favoritePath, body: favoriteBody, session: true, lineups: fakeLineups{err: lineups.ErrNotFound}, want: 404},
		{name: "list demos", method: "GET", path: "/demos", session: true, want: 200},
		{name: "list strats", method: "GET", path: "/strats", session: true, want: 200},
		{name: "list strats without session", method: "GET", path: "/strats", want: 401},
		{name: "list strats with invalid input", method: "GET", path: "/strats", session: true, strats: fakeStrats{err: strats.ErrInvalidInput}, want: 400},
		{name: "create a strat", method: "POST", path: "/strats", body: newStratBody, session: true, want: 201},
		{name: "create a strat without session", method: "POST", path: "/strats", body: newStratBody, want: 401},
		{name: "create a strat with invalid input", method: "POST", path: "/strats", body: newStratBody, session: true, strats: fakeStrats{err: strats.ErrInvalidInput}, want: 400},
		{name: "get a strat", method: "GET", path: stratPath, session: true, want: 200},
		{name: "get a strat without session", method: "GET", path: stratPath, want: 401},
		{name: "get a strat that is unknown", method: "GET", path: stratPath, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "get a strat with a malformed id", method: "GET", path: "/strats/not-a-uuid", session: true, want: 400},
		{name: "update a strat", method: "PUT", path: stratPath, body: stratBody, session: true, want: 200},
		{name: "update a strat without session", method: "PUT", path: stratPath, body: stratBody, want: 401},
		{name: "update a strat that is unknown", method: "PUT", path: stratPath, body: stratBody, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "update a strat with a malformed id", method: "PUT", path: "/strats/not-a-uuid", body: stratBody, session: true, want: 400},
		{name: "update a strat of somebody else", method: "PUT", path: stratPath, body: stratBody, session: true, strats: fakeStrats{err: strats.ErrForbidden}, want: 403},
		{name: "delete a strat", method: "DELETE", path: stratPath, session: true, want: 204},
		{name: "delete a strat without session", method: "DELETE", path: stratPath, want: 401},
		{name: "delete a strat that is unknown", method: "DELETE", path: stratPath, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "delete a strat with a malformed id", method: "DELETE", path: "/strats/not-a-uuid", session: true, want: 400},
		{name: "delete a strat of somebody else", method: "DELETE", path: stratPath, session: true, strats: fakeStrats{err: strats.ErrForbidden}, want: 403},
		{name: "copy a strat", method: "POST", path: stratPath + "/copy", session: true, want: 201},
		{name: "copy a strat without session", method: "POST", path: stratPath + "/copy", want: 401},
		{name: "copy a strat that is unknown", method: "POST", path: stratPath + "/copy", session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "copy a strat with a malformed id", method: "POST", path: "/strats/not-a-uuid/copy", session: true, want: 400},
		{name: "update an outdated strat", method: "PUT", path: stratPath, body: stratBody, session: true, strats: fakeStrats{err: strats.ErrOutdated}, want: 409},
		{name: "watch a strat", method: "GET", path: livePath, session: true, want: 200},
		{name: "watch a strat without session", method: "GET", path: livePath, want: 401},
		{name: "watch a strat that is unknown", method: "GET", path: livePath, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "watch a strat with a malformed id", method: "GET", path: "/strats/not-a-uuid/live", session: true, want: 400},
		{name: "present a strat", method: "PUT", path: livePath, body: viewBody, session: true, want: 204},
		{name: "present a strat without session", method: "PUT", path: livePath, body: viewBody, want: 401},
		{name: "present a strat that is unknown", method: "PUT", path: livePath, body: viewBody, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "present a strat with a malformed id", method: "PUT", path: "/strats/not-a-uuid/live", body: viewBody, session: true, want: 400},
		{name: "end a live strat", method: "DELETE", path: livePath, session: true, want: 204},
		{name: "end a live strat without session", method: "DELETE", path: livePath, want: 401},
		{name: "end a live strat that is unknown", method: "DELETE", path: livePath, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "end a live strat with a malformed id", method: "DELETE", path: "/strats/not-a-uuid/live", session: true, want: 400},
		{name: "sketch on a strat", method: "POST", path: sketchPath, body: sketchBody, session: true, live: true, want: 204},
		{name: "sketch on a strat without session", method: "POST", path: sketchPath, body: sketchBody, want: 401},
		{name: "sketch on a strat that is unknown", method: "POST", path: sketchPath, body: sketchBody, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "sketch on a strat with a malformed id", method: "POST", path: "/strats/not-a-uuid/live/sketches", body: sketchBody, session: true, want: 400},
		{name: "clear the sketches", method: "DELETE", path: sketchPath, session: true, live: true, want: 204},
		{name: "clear the sketches without session", method: "DELETE", path: sketchPath, want: 401},
		{name: "clear the sketches that is unknown", method: "DELETE", path: sketchPath, session: true, strats: fakeStrats{err: strats.ErrNotFound}, want: 404},
		{name: "clear the sketches with a malformed id", method: "DELETE", path: "/strats/not-a-uuid/live/sketches", session: true, want: 400},
		{name: "present the strat of somebody else", method: "PUT", path: livePath, body: viewBody, session: true, strats: fakeStrats{foreign: true}, want: 403},
		{name: "end the live strat of somebody else", method: "DELETE", path: livePath, session: true, strats: fakeStrats{foreign: true}, want: 403},
		{name: "sketch as a guest without permission", method: "POST", path: sketchPath, body: sketchBody, session: true, strats: fakeStrats{foreign: true}, live: true, want: 403},
		{name: "list demos without session", method: "GET", path: "/demos", want: 401},
		{name: "create a demo", method: "POST", path: "/demos", body: demoBody, session: true, want: 201},
		{name: "create a demo without session", method: "POST", path: "/demos", body: demoBody, want: 401},
		{name: "get a demo", method: "GET", path: demoPath, session: true, want: 200},
		{name: "get a demo without session", method: "GET", path: demoPath, want: 401},
		{name: "list the throws of a demo", method: "GET", path: throwsPath, session: true, want: 200},
		{name: "list the throws of a demo without session", method: "GET", path: throwsPath, want: 401},
		{name: "list the throws of an unknown demo", method: "GET", path: throwsPath, session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "list the throws with a malformed id", method: "GET", path: "/demos/not-a-uuid/throws", session: true, want: 400},
		{name: "list the rounds of a demo", method: "GET", path: roundsPath, session: true, want: 200},
		{name: "list the rounds of a demo without session", method: "GET", path: roundsPath, want: 401},
		{name: "list the rounds of a demo that is unknown", method: "GET", path: roundsPath, session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "get a round of a demo", method: "GET", path: roundsPath + "/2", session: true, want: 200},
		{name: "get a round of a demo without session", method: "GET", path: roundsPath + "/2", want: 401},
		{name: "get a round of a demo that is unknown", method: "GET", path: roundsPath + "/2", session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "list the rounds of a malformed demo", method: "GET", path: "/demos/x/rounds", session: true, want: 400},
		{name: "get a round with a malformed number", method: "GET", path: roundsPath + "/x", session: true, want: 400},
		{name: "delete a demo", method: "DELETE", path: demoPath, session: true, want: 204},
		{name: "delete a demo without session", method: "DELETE", path: demoPath, want: 401},
		{name: "add a part", method: "PUT", path: partPath, body: "part", session: true, want: 200},
		{name: "add a part without session", method: "PUT", path: partPath, body: "part", want: 401},
		{name: "get an unknown demo", method: "GET", path: demoPath, session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "delete an unknown demo", method: "DELETE", path: demoPath, session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "add a part to an unknown demo", method: "PUT", path: partPath, body: "part", session: true, demos: fakeDemos{err: demos.ErrNotFound}, want: 404},
		{name: "get a demo with a malformed id", method: "GET", path: "/demos/not-a-uuid", session: true, want: 400},
		{name: "delete a demo with a malformed id", method: "DELETE", path: "/demos/not-a-uuid", session: true, want: 400},
		{name: "create a demo that is refused with 400", method: "POST", path: "/demos", body: demoBody, session: true, demos: fakeDemos{err: demos.ErrInvalidInput}, want: 400},
		{name: "create a demo that is refused with 409", method: "POST", path: "/demos", body: demoBody, session: true, demos: fakeDemos{err: demos.ErrTooMany}, want: 409},
		{name: "create a demo that is refused with 413", method: "POST", path: "/demos", body: demoBody, session: true, demos: fakeDemos{err: demos.ErrTooLarge}, want: 413},
		{name: "create a demo that is refused with 415", method: "POST", path: "/demos", body: demoBody, session: true, demos: fakeDemos{err: demos.ErrNotADemo}, want: 415},
		{name: "add a part that is refused with 400", method: "PUT", path: partPath, body: "part", session: true, demos: fakeDemos{err: demos.ErrInvalidInput}, want: 400},
		{name: "add a part that is refused with 409", method: "PUT", path: partPath, body: "part", session: true, demos: fakeDemos{err: demos.ErrWrongOffset}, want: 409},
		{name: "add a part that is refused with 415", method: "PUT", path: partPath, body: "part", session: true, demos: fakeDemos{err: demos.ErrNotADemo}, want: 415},
		{name: "add a part that is too large", method: "PUT", path: partPath, body: strings.Repeat("x", demos.MaxPartSize+1), session: true, want: 413},
	}

	tests = append(tests, adminContractCases()...)

	covered := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hub := live.NewHub()
			if tt.live {
				hub.Present(stratID, 1, stratID, false)
				defer hub.Close()
			}
			handler := server.New(fakePinger{err: tt.pingErr}, &tt.auth, &tt.maps, &tt.lineups, &tt.demos, &tt.strats, &tt.usage, &tt.news, hub, server.Options{})

			// The same request is built twice: once for the router lookup, once
			// to be served (a request body can only be read once).
			lookup := httptest.NewRequest(tt.method, tt.path, nil)
			route, pathParams, err := router.FindRoute(lookup)
			if err != nil {
				t.Fatalf("route %s %s is not in the specification: %v", tt.method, tt.path, err)
			}
			covered[tt.method+" "+route.Path+" "+strconv.Itoa(tt.want)] = true
			rec := send(handler, tt.method, tt.path, tt.body, tt.session)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}

			err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
				RequestValidationInput: &openapi3filter.RequestValidationInput{Request: lookup, PathParams: pathParams, Route: route},
				Status:                 rec.Code,
				Header:                 rec.Header(),
				Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
				Options:                &openapi3filter.Options{IncludeResponseStatus: true},
			})
			if err != nil {
				t.Errorf("response does not match the contract: %v", err)
			}
		})
	}

	t.Run("every documented status is covered", func(t *testing.T) {
		for path, item := range doc.Paths.Map() {
			for method, op := range item.Operations() {
				for status := range op.Responses.Map() {
					if !covered[method+" "+path+" "+status] {
						t.Errorf("%s %s answers %s in the specification but no contract test triggers it", method, path, status)
					}
				}
			}
		}
	})
}

// TestEverySpecOperationIsServed fails when the specification declares an
// operation that the handler does not answer.
func TestEverySpecOperationIsServed(t *testing.T) {
	doc := loadSpec(t)
	h := server.New(fakePinger{}, &fakeAuth{}, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{})

	for path, item := range doc.Paths.Map() {
		for method := range item.Operations() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
				t.Errorf("%s %s is in the specification but answered %d", method, path, rec.Code)
			}
		}
	}
}
