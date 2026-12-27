// Package server contains the HTTP handler and the server lifecycle.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/imaging"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
	"github.com/LuftigerLuca/granata/backend/internal/news"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
	"github.com/LuftigerLuca/granata/backend/internal/usage"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second

	maxUploadBytes = 10_000_000

	sessionCookieName = "granata_session"
)

// Pinger reports whether a dependency (the database) is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Auth is what the handlers need from the authentication service.
type Auth interface {
	Register(ctx context.Context, client, username, password, code string) (auth.User, auth.Session, error)
	Login(ctx context.Context, client, username, password string) (auth.User, auth.Session, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (auth.User, error)
	CheckSession(ctx context.Context, token string) (auth.User, error)
	CreateInvitation(ctx context.Context, createdBy uuid.NullUUID) (auth.Invitation, error)
	ResetPassword(ctx context.Context, client, token, password string) (uuid.UUID, error)

	Accounts(ctx context.Context) ([]auth.Account, error)
	ChangeAccount(ctx context.Context, id uuid.UUID, change auth.AccountChange) error
	DeleteAccount(ctx context.Context, id uuid.UUID, recipient uuid.NullUUID) (auth.Leftovers, error)
	CreatePasswordReset(ctx context.Context, user uuid.UUID) (auth.PasswordReset, error)
	Invitations(ctx context.Context) ([]auth.IssuedInvitation, error)
	RevokeInvitation(ctx context.Context, id uuid.UUID) error
}

// Maps is what the handlers need from the map service.
type Maps interface {
	List(ctx context.Context) ([]maps.Map, error)
	Get(ctx context.Context, slug string) (maps.Map, error)
	Pool(ctx context.Context) ([]maps.PoolEntry, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) error
}

// Lineups is what the handlers need from the lineup service.
type Lineups interface {
	Create(ctx context.Context, owner uuid.UUID, in lineups.Input) (lineups.Lineup, error)
	CreateAll(ctx context.Context, owner uuid.UUID, inputs []lineups.Input) ([]lineups.Lineup, error)
	Update(ctx context.Context, user access.User, id uuid.UUID, in lineups.Input) (lineups.Lineup, error)
	Get(ctx context.Context, viewer access.User, id uuid.UUID) (lineups.Lineup, error)
	List(ctx context.Context, viewer access.User, filter lineups.Filter) (lineups.Page, error)
	Tags(ctx context.Context, mapSlug string) ([]string, error)
	CreateSet(ctx context.Context, owner uuid.UUID, mapSlug string, in lineups.SetInput) (lineups.Set, error)
	UpdateSet(ctx context.Context, user access.User, id uuid.UUID, in lineups.SetInput) (lineups.Set, error)
	DeleteSet(ctx context.Context, user access.User, id uuid.UUID) error
	ListSets(ctx context.Context, viewer access.User) ([]lineups.Set, error)
	GetSet(ctx context.Context, viewer access.User, id uuid.UUID) (lineups.Set, []lineups.Lineup, error)
	AddToSet(ctx context.Context, user access.User, set, lineup uuid.UUID) error
	RemoveFromSet(ctx context.Context, user access.User, set, lineup uuid.UUID) error
	SortSet(ctx context.Context, user access.User, set uuid.UUID, order []uuid.UUID) error
	SetFavorite(ctx context.Context, user, lineup uuid.UUID, favorite bool) error
	LineupShare(ctx context.Context, owner, id uuid.UUID) (string, error)
	ShareLineup(ctx context.Context, owner, id uuid.UUID) (string, error)
	UnshareLineup(ctx context.Context, owner, id uuid.UUID) error
	SetShare(ctx context.Context, owner, id uuid.UUID) (string, error)
	ShareSet(ctx context.Context, owner, id uuid.UUID) (string, error)
	UnshareSet(ctx context.Context, owner, id uuid.UUID) error
	SharedLineup(ctx context.Context, viewer uuid.UUID, token string) (lineups.Share, lineups.Lineup, error)
	SharedSet(ctx context.Context, viewer uuid.UUID, token string) (lineups.Share, lineups.Set, []lineups.Lineup, error)
	CopySharedLineup(ctx context.Context, user uuid.UUID, token string) (id uuid.UUID, created bool, err error)
	CopySharedSet(ctx context.Context, user uuid.UUID, token string) (id uuid.UUID, created bool, err error)
	SharedLineupMedia(ctx context.Context, token string, media uuid.UUID) ([]byte, error)
	SharedSetMedia(ctx context.Context, token string, media uuid.UUID) ([]byte, error)
	Delete(ctx context.Context, user access.User, id uuid.UUID) error
	AddMedia(ctx context.Context, user access.User, lineup uuid.UUID, data []byte) (lineups.Media, error)
	ReadMedia(ctx context.Context, lineup, media uuid.UUID) ([]byte, error)
	DeleteMedia(ctx context.Context, user access.User, lineup, media uuid.UUID) error
	RemoveFiles(ctx context.Context, names []string)
	AllTags(ctx context.Context) ([]lineups.TagUsage, error)
	RenameTag(ctx context.Context, id uuid.UUID, name string, merge bool) error
	DeleteTag(ctx context.Context, id uuid.UUID) error
}

// Demos is what the handlers need from the demo service.
type Demos interface {
	Create(ctx context.Context, owner uuid.UUID, fileName string, size int64) (demos.Import, error)
	List(ctx context.Context, owner uuid.UUID) ([]demos.Import, error)
	Get(ctx context.Context, owner, id uuid.UUID) (demos.Import, error)
	Throws(ctx context.Context, owner, id uuid.UUID) ([]demos.Throw, error)
	Rounds(ctx context.Context, owner, id uuid.UUID) ([]demos.Round, error)
	Round(ctx context.Context, owner, id uuid.UUID, number int32) (demos.RoundDetails, error)
	AddPart(ctx context.Context, owner, id uuid.UUID, offset int64, data []byte) (demos.Import, error)
	Delete(ctx context.Context, owner, id uuid.UUID) error
	ListAll(ctx context.Context) ([]demos.OwnedImport, error)
	DeleteAny(ctx context.Context, id uuid.UUID) error
}

// Strats is what the handlers need from the strat service.
type Strats interface {
	Create(ctx context.Context, owner uuid.UUID, in strats.New, plan stratplan.Plan) (strats.Strat, error)
	List(ctx context.Context, viewer access.User, filter strats.Filter) ([]strats.Strat, error)
	Get(ctx context.Context, viewer access.User, id uuid.UUID) (strats.Strat, stratplan.Plan, error)
	Update(ctx context.Context, user access.User, id uuid.UUID, in strats.Update) (strats.Strat, stratplan.Plan, error)
	Delete(ctx context.Context, user access.User, id uuid.UUID) error
	Copy(ctx context.Context, user, source uuid.UUID) (strats.Strat, error)
}

// Usage is what the handlers need from the service that measures the storage.
type Usage interface {
	Measure(ctx context.Context) (usage.Usage, error)
}

// News is what the handlers need from the service that knows what is new for a user.
type News interface {
	List(ctx context.Context, user uuid.UUID) (news.News, error)
}

// Options configures the handler.
type Options struct {
	// CookieSecure marks the session cookie as Secure.
	CookieSecure bool
	// TrustedProxies is the number of reverse proxies in front of the application that
	// append to X-Forwarded-For. The Next.js server is not one of them.
	TrustedProxies int
}

// New returns the HTTP handler of the backend. The routes and the shape of
// every response are defined by api/openapi.yaml.
func New(db Pinger, authSvc Auth, mapsSvc Maps, lineupsSvc Lineups, demosSvc Demos, stratsSvc Strats, usageSvc Usage, newsSvc News, hub *live.Hub, opts Options) http.Handler {
	svc := service{db: db, auth: authSvc, maps: mapsSvc, lineups: lineupsSvc, demos: demosSvc, strats: stratsSvc, usage: usageSvc, news: newsSvc, live: hub, cookieSecure: opts.CookieSecure}
	return withClient(svc.adminOnly(newHandler(svc)), opts.TrustedProxies)
}

func newHandler(si api.StrictServerInterface) http.Handler {
	strict := api.NewStrictHandlerWithOptions(si, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: responseError,
	})
	// The wrapper that binds path and cookie parameters has its own error handler;
	// without this a malformed id would be answered in plain text.
	return api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       http.NewServeMux(),
		ErrorHandlerFunc: requestError,
	})
}

// service implements the operations of the API.
type service struct {
	db           Pinger
	auth         Auth
	maps         Maps
	lineups      Lineups
	demos        Demos
	strats       Strats
	usage        Usage
	news         News
	live         *live.Hub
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
	var blocked *auth.TooManyAttemptsError
	user, session, err := s.auth.Register(ctx, clientFrom(ctx), body.Username, body.Password, body.InvitationCode)
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return api.Register400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, auth.ErrInvalidInvitation):
		return api.Register403JSONResponse{Code: "invalid_invitation", Message: "The invitation code is unknown, expired or already used."}, nil
	case errors.Is(err, auth.ErrUsernameTaken):
		return api.Register409JSONResponse{Code: "username_taken", Message: "This username is already taken."}, nil
	case errors.As(err, &blocked):
		return api.Register429JSONResponse{Body: tooManyAttempts(blocked), Headers: api.Register429ResponseHeaders{RetryAfter: new(blocked.Seconds())}}, nil
	case err != nil:
		return nil, err
	}
	cookie := s.sessionCookie(session)
	return api.Register201JSONResponse{Body: toAPIUser(user), Headers: api.Register201ResponseHeaders{SetCookie: &cookie}}, nil
}

func (s service) Login(ctx context.Context, request api.LoginRequestObject) (api.LoginResponseObject, error) {
	body := request.Body
	var blocked *auth.TooManyAttemptsError
	user, session, err := s.auth.Login(ctx, clientFrom(ctx), body.Username, body.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		return api.Login401JSONResponse{Code: "invalid_credentials", Message: "Wrong username or password."}, nil
	case errors.Is(err, auth.ErrBlocked):
		return api.Login403JSONResponse{Code: "account_blocked", Message: "This account is blocked. Ask an admin about it."}, nil
	case errors.As(err, &blocked):
		return api.Login429JSONResponse{Body: tooManyAttempts(blocked), Headers: api.Login429ResponseHeaders{RetryAfter: new(blocked.Seconds())}}, nil
	case err != nil:
		return nil, err
	}
	cookie := s.sessionCookie(session)
	return api.Login200JSONResponse{Body: toAPIUser(user), Headers: api.Login200ResponseHeaders{SetCookie: &cookie}}, nil
}

func tooManyAttempts(blocked *auth.TooManyAttemptsError) api.Error {
	wait := "1 minute"
	if minutes := (blocked.Seconds() + 59) / 60; minutes > 1 {
		wait = fmt.Sprintf("%d minutes", minutes)
	}
	return api.Error{Code: "too_many_attempts", Message: "Too many failed attempts. Try again in " + wait + "."}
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

func (s service) ListLineups(ctx context.Context, request api.ListLineupsRequestObject) (api.ListLineupsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListLineups401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	page, err := s.lineups.List(ctx, user.Access(), toLineupFilter(request.Params))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.ListLineups400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.ListLineups200JSONResponse{Items: toAPILineups(page.Lineups), HasMore: page.HasMore}, nil
}

func (s service) ListTags(ctx context.Context, request api.ListTagsRequestObject) (api.ListTagsResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListTags401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	tags, err := s.lineups.Tags(ctx, valueOr(request.Params.Map, ""))
	if err != nil {
		return nil, err
	}
	return append(api.ListTags200JSONResponse{}, tags...), nil
}

func toLineupFilter(p api.ListLineupsParams) lineups.Filter {
	filter := lineups.Filter{
		Map:      valueOr(p.Map, ""),
		Side:     dbgen.TeamSide(valueOr(p.Side, "")),
		Tags:     valueOr(p.Tag, nil),
		Search:   valueOr(p.Q, ""),
		Mine:     valueOr(p.Mine, false),
		Favorite: valueOr(p.Favorite, false),
		Limit:    valueOr(p.Limit, lineups.DefaultPageSize),
		Offset:   valueOr(p.Offset, 0),
	}
	for _, t := range valueOr(p.GrenadeType, nil) {
		filter.GrenadeTypes = append(filter.GrenadeTypes, dbgen.GrenadeType(t))
	}
	return filter
}

// optional leaves out an empty text.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

// valueOr returns the value of an optional parameter, or fallback without one.
func valueOr[T any](v *T, fallback T) T {
	if v == nil {
		return fallback
	}
	return *v
}

func (s service) CreateLineup(ctx context.Context, request api.CreateLineupRequestObject) (api.CreateLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	created, err := s.lineups.Create(ctx, user.ID, toLineupInput(*request.Body))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.CreateLineup400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateLineup201JSONResponse(toAPILineup(created)), nil
}

func (s service) CreateLineups(ctx context.Context, request api.CreateLineupsRequestObject) (api.CreateLineupsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateLineups401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	inputs := make([]lineups.Input, len(*request.Body))
	for i, in := range *request.Body {
		inputs[i] = toLineupInput(in)
	}
	created, err := s.lineups.CreateAll(ctx, user.ID, inputs)
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.CreateLineups400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	body := make(api.CreateLineups201JSONResponse, len(created))
	for i, l := range created {
		body[i] = toAPILineup(l)
	}
	return body, nil
}

func (s service) GetLineup(ctx context.Context, request api.GetLineupRequestObject) (api.GetLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	found, err := s.lineups.Get(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetLineup404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetLineup200JSONResponse(toAPILineup(found)), nil
}

func (s service) UpdateLineup(ctx context.Context, request api.UpdateLineupRequestObject) (api.UpdateLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	updated, err := s.lineups.Update(ctx, user.Access(), request.Id, toLineupInput(*request.Body))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.UpdateLineup400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.UpdateLineup404JSONResponse(lineupNotFound()), nil
	case errors.Is(err, lineups.ErrInSet):
		return api.UpdateLineup409JSONResponse{Code: "lineup_in_set", Message: "The map of a lineup cannot change while it is in a set."}, nil
	case errors.Is(err, lineups.ErrInStrat):
		return api.UpdateLineup409JSONResponse{Code: "lineup_in_strat", Message: "The map of a lineup cannot change while it is in a strat."}, nil
	case err != nil:
		return nil, err
	}
	return api.UpdateLineup200JSONResponse(toAPILineup(updated)), nil
}

func (s service) DeleteLineup(ctx context.Context, request api.DeleteLineupRequestObject) (api.DeleteLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.Delete(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.DeleteLineup404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.DeleteLineup204Response{}, nil
}

func (s service) AddLineupMedia(ctx context.Context, request api.AddLineupMediaRequestObject) (api.AddLineupMediaResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.AddLineupMedia401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	// The real type is detected from the data. The header still has to name an image,
	// because a page of another origin cannot send such a request without asking first.
	if !strings.HasPrefix(request.ContentType, "image/") {
		return api.AddLineupMedia415JSONResponse{Code: "unsupported_type", Message: imaging.ErrUnsupportedType.Error()}, nil
	}
	data, err := io.ReadAll(io.LimitReader(request.Body, maxUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxUploadBytes {
		return api.AddLineupMedia413JSONResponse{Code: "too_large", Message: "The file is larger than 10 MB."}, nil
	}
	media, err := s.lineups.AddMedia(ctx, user.Access(), request.Id, data)
	switch {
	case errors.Is(err, imaging.ErrUnsupportedType):
		return api.AddLineupMedia415JSONResponse{Code: "unsupported_type", Message: err.Error()}, nil
	case errors.Is(err, imaging.ErrTooLarge):
		return api.AddLineupMedia413JSONResponse{Code: "too_large", Message: err.Error()}, nil
	case errors.Is(err, imaging.ErrDamaged):
		return api.AddLineupMedia400JSONResponse{Code: "invalid_image", Message: imaging.ErrDamaged.Error()}, nil
	case errors.Is(err, lineups.ErrMediaLimit):
		return api.AddLineupMedia409JSONResponse{Code: "media_limit", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.AddLineupMedia404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.AddLineupMedia201JSONResponse{Id: media.ID}, nil
}

func (s service) GetLineupMedia(ctx context.Context, request api.GetLineupMediaRequestObject) (api.GetLineupMediaResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetLineupMedia401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	data, err := s.lineups.ReadMedia(ctx, request.Id, request.MediaId)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetLineupMedia404JSONResponse(mediaNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetLineupMedia200ImagewebpResponse{
		Body:          bytes.NewReader(data),
		ContentLength: int64(len(data)),
		Headers:       api.GetLineupMedia200ResponseHeaders{CacheControl: "private, max-age=3600"},
	}, nil
}

func (s service) DeleteLineupMedia(ctx context.Context, request api.DeleteLineupMediaRequestObject) (api.DeleteLineupMediaResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteLineupMedia401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.DeleteMedia(ctx, user.Access(), request.Id, request.MediaId)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.DeleteLineupMedia404JSONResponse(mediaNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.DeleteLineupMedia204Response{}, nil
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

func toLineupInput(in api.LineupInput) lineups.Input {
	input := lineups.Input{
		Map: in.Map, ThrowLayer: in.ThrowLayer, TargetLayer: in.TargetLayer,
		Title:       in.Title,
		GrenadeType: dbgen.GrenadeType(in.GrenadeType), Side: dbgen.TeamSide(in.Side),
		Technique: dbgen.ThrowTechnique(in.Technique), Strength: dbgen.ThrowStrength(in.Strength),
		Throw:  lineups.Position{X: in.Throw.X, Y: in.Throw.Y, Z: in.Throw.Z},
		Target: lineups.Position{X: in.Target.X, Y: in.Target.Y, Z: in.Target.Z},
		Pitch:  in.Pitch, Yaw: in.Yaw,
	}
	if in.Description != nil {
		input.Description = *in.Description
	}
	if in.Tags != nil {
		input.Tags = *in.Tags
	}
	return input
}

func toAPILineup(l lineups.Lineup) api.Lineup {
	media := make([]api.LineupMedia, len(l.Media))
	for i, m := range l.Media {
		media[i] = api.LineupMedia{Id: m.ID}
	}
	return api.Lineup{
		Id: l.ID, Map: l.Map, ThrowLayer: l.ThrowLayer, TargetLayer: l.TargetLayer,
		Title: l.Title, Description: l.Description,
		GrenadeType: api.GrenadeType(l.GrenadeType), Side: api.TeamSide(l.Side),
		Technique: api.ThrowTechnique(l.Technique), Strength: api.ThrowStrength(l.Strength),
		Throw:  api.GamePosition{X: l.Throw.X, Y: l.Throw.Y, Z: l.Throw.Z},
		Target: api.GamePosition{X: l.Target.X, Y: l.Target.Y, Z: l.Target.Z},
		Pitch:  l.Pitch, Yaw: l.Yaw,
		Tags:       l.Tags,
		Owner:      optional(l.Owner),
		Editable:   l.Editable,
		CopiedFrom: optional(l.CopiedFrom),
		Favorite:   l.Favorite,
		Media:      media,
		CreatedAt:  l.CreatedAt, UpdatedAt: l.UpdatedAt,
	}
}

func toAPILineups(list []lineups.Lineup) []api.Lineup {
	items := make([]api.Lineup, len(list))
	for i, l := range list {
		items[i] = toAPILineup(l)
	}
	return items
}

func lineupNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no lineup with this id."}
}

func mediaNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no screenshot with this id."}
}

func toAPIUser(u auth.User) api.User {
	return api.User{Id: u.ID, Username: u.Username, Admin: u.Admin}
}

func unauthenticated() api.Error {
	return api.Error{Code: "unauthenticated", Message: "You are not logged in."}
}

// requestError answers requests the generated code could not parse.
func requestError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusBadRequest, "invalid_request", "The request is malformed.")
}

// responseError answers when an operation failed unexpectedly. All operations that need the
// files of the screenshots share the answer for a storage that is down.
func responseError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, lineups.ErrStorage) {
		// The route and not the path, which has the token of a shared lineup or set.
		slog.ErrorContext(r.Context(), "the storage of the screenshots failed", "route", r.Pattern, "error", err)
		writeError(w, http.StatusServiceUnavailable, "storage_unavailable", "The screenshots are not available right now. Try again later.")
		return
	}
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
