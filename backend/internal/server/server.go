// Package server contains the HTTP handler and the server lifecycle.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second

	sessionCookieName = "granata_session"
)

// Pinger reports whether a dependency (the database) is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Auth is what the handlers need from the authentication service.
type Auth interface {
	Register(ctx context.Context, username, password, code string) (auth.User, auth.Session, error)
	Login(ctx context.Context, username, password string) (auth.User, auth.Session, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (auth.User, error)
	CreateInvitation(ctx context.Context, createdBy uuid.NullUUID) (auth.Invitation, error)
}

// Maps is what the handlers need from the map service.
type Maps interface {
	List(ctx context.Context) ([]maps.Map, error)
	Get(ctx context.Context, slug string) (maps.Map, error)
}

// Options configures the handler.
type Options struct {
	// CookieSecure marks the session cookie as Secure.
	CookieSecure bool
}

// New returns the HTTP handler of the backend. The routes and the shape of
// every response are defined by api/openapi.yaml.
func New(db Pinger, authSvc Auth, mapsSvc Maps, opts Options) http.Handler {
	return newHandler(service{db: db, auth: authSvc, maps: mapsSvc, cookieSecure: opts.CookieSecure})
}

func newHandler(si api.StrictServerInterface) http.Handler {
	strict := api.NewStrictHandlerWithOptions(si, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: responseError,
	})
	return api.HandlerFromMux(strict, http.NewServeMux())
}

// service implements the operations of the API.
type service struct {
	db           Pinger
	auth         Auth
	maps         Maps
	cookieSecure bool
}

func (service) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (s service) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	if err := s.db.Ping(ctx); err != nil {
		return api.GetReadiness503JSONResponse{Code: "database_unavailable", Message: "The database is not reachable."}, nil
	}
	return api.GetReadiness200JSONResponse{Status: api.Ok}, nil
}

func (s service) Register(ctx context.Context, request api.RegisterRequestObject) (api.RegisterResponseObject, error) {
	body := request.Body
	user, session, err := s.auth.Register(ctx, body.Username, body.Password, body.InvitationCode)
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return api.Register400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, auth.ErrInvalidInvitation):
		return api.Register403JSONResponse{Code: "invalid_invitation", Message: "The invitation code is unknown, expired or already used."}, nil
	case errors.Is(err, auth.ErrUsernameTaken):
		return api.Register409JSONResponse{Code: "username_taken", Message: "This username is already taken."}, nil
	case err != nil:
		return nil, err
	}
	cookie := s.sessionCookie(session)
	return api.Register201JSONResponse{Body: toAPIUser(user), Headers: api.Register201ResponseHeaders{SetCookie: &cookie}}, nil
}

func (s service) Login(ctx context.Context, request api.LoginRequestObject) (api.LoginResponseObject, error) {
	body := request.Body
	user, session, err := s.auth.Login(ctx, body.Username, body.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		return api.Login401JSONResponse{Code: "invalid_credentials", Message: "Wrong username or password."}, nil
	case err != nil:
		return nil, err
	}
	cookie := s.sessionCookie(session)
	return api.Login200JSONResponse{Body: toAPIUser(user), Headers: api.Login200ResponseHeaders{SetCookie: &cookie}}, nil
}

func (s service) Logout(ctx context.Context, request api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	if token := request.Params.GranataSession; token != nil {
		if err := s.auth.Logout(ctx, *token); err != nil {
			return nil, err
		}
	}
	cookie := s.clearedCookie()
	return api.Logout204Response{Headers: api.Logout204ResponseHeaders{SetCookie: &cookie}}, nil
}

func (s service) GetCurrentUser(ctx context.Context, request api.GetCurrentUserRequestObject) (api.GetCurrentUserResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetCurrentUser401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	return api.GetCurrentUser200JSONResponse(toAPIUser(user)), nil
}

func (s service) CreateInvitation(ctx context.Context, request api.CreateInvitationRequestObject) (api.CreateInvitationResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateInvitation401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	invitation, err := s.auth.CreateInvitation(ctx, uuid.NullUUID{UUID: user.ID, Valid: true})
	if err != nil {
		return nil, err
	}
	return api.CreateInvitation201JSONResponse{Code: invitation.Code, ExpiresAt: invitation.ExpiresAt}, nil
}

func (s service) ListMaps(ctx context.Context, request api.ListMapsRequestObject) (api.ListMapsResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListMaps401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	list, err := s.maps.List(ctx)
	if err != nil {
		return nil, err
	}
	body := make(api.ListMaps200JSONResponse, 0, len(list))
	for _, m := range list {
		body = append(body, toAPIMap(m))
	}
	return body, nil
}

func (s service) GetMap(ctx context.Context, request api.GetMapRequestObject) (api.GetMapResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetMap401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	m, err := s.maps.Get(ctx, request.Slug)
	switch {
	case errors.Is(err, maps.ErrNotFound):
		return api.GetMap404JSONResponse{Code: "not_found", Message: "There is no map with this name."}, nil
	case err != nil:
		return nil, err
	}
	return api.GetMap200JSONResponse(toAPIMap(m)), nil
}

// authenticate resolves the session cookie to a user.
func (s service) authenticate(ctx context.Context, token *api.SessionCookie) (auth.User, error) {
	if token == nil {
		return auth.User{}, auth.ErrUnauthenticated
	}
	return s.auth.Authenticate(ctx, *token)
}

// Secure is configurable on purpose: it is only switched off for local
// development over plain HTTP (COOKIE_SECURE=false), which gosec cannot see.

func (s service) sessionCookie(session auth.Session) string {
	return (&http.Cookie{ //nolint:gosec // Secure comes from the configuration, see above
		Name:     sessionCookieName,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	}).String()
}

func (s service) clearedCookie() string {
	return (&http.Cookie{ //nolint:gosec // Secure comes from the configuration, see above
		Name:     sessionCookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	}).String()
}

func toAPIMap(m maps.Map) api.Map {
	layers := make([]api.MapLayer, 0, len(m.Layers))
	for _, l := range m.Layers {
		layer := api.MapLayer{
			Id:          l.ID,
			Slug:        l.Slug,
			Name:        l.Name,
			Position:    l.Position,
			AltitudeMin: l.AltitudeMin,
			AltitudeMax: l.AltitudeMax,
		}
		if r := l.Radar; r != nil {
			layer.Radar = &api.Radar{
				ImagePath: r.ImagePath,
				Width:     r.Width,
				Height:    r.Height,
				OriginX:   r.OriginX,
				OriginY:   r.OriginY,
				Scale:     r.Scale,
			}
		}
		layers = append(layers, layer)
	}
	return api.Map{Id: m.ID, Slug: m.Slug, Name: m.Name, Layers: layers}
}

func toAPIUser(u auth.User) api.User {
	return api.User{Id: u.ID, Username: u.Username}
}

func unauthenticated() api.Error {
	return api.Error{Code: "unauthenticated", Message: "You are not logged in."}
}

// requestError answers requests the generated code could not parse.
func requestError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusBadRequest, "invalid_request", "The request is malformed.")
}

// responseError answers when an operation failed unexpectedly.
func responseError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(api.Error{Code: code, Message: message})
}

// Serve serves h on ln until ctx is cancelled, then shuts down gracefully.
// It returns early with the error if the listener fails.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
