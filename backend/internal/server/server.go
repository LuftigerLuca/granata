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

// Options configures the handler.
type Options struct {
	// CookieSecure marks the session cookie as Secure.
	CookieSecure bool
}

// New returns the HTTP handler of the backend. The routes and the shape of
// every response are defined by api/openapi.yaml.
func New(db Pinger, authSvc Auth, opts Options) http.Handler {
	return newHandler(service{db: db, auth: authSvc, cookieSecure: opts.CookieSecure})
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
