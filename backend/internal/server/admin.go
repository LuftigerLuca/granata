package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/maps"
)

// adminOnly lets only admins through to the operations under /admin. It is the only check of
// the role there, so that a new operation cannot forget it. It comes before the router, so
// that nobody else gets as far as the check of the parameters.
func (s service) adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The router only serves clean paths, so there is no other way to spell these.
		if !strings.HasPrefix(r.URL.Path, "/admin/") {
			next.ServeHTTP(w, r)
			return
		}
		var token *api.SessionCookie
		if cookie, err := r.Cookie(sessionCookieName); err == nil {
			token = &cookie.Value
		}
		user, err := s.authenticate(r.Context(), token)
		switch {
		case errors.Is(err, auth.ErrUnauthenticated):
			writeError(w, http.StatusUnauthorized, unauthenticated().Code, unauthenticated().Message)
		case err != nil:
			responseError(w, r, err)
		case !user.Admin:
			writeError(w, http.StatusForbidden, "forbidden", "Only admins can do this.")
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func (s service) ListAccounts(ctx context.Context, _ api.ListAccountsRequestObject) (api.ListAccountsResponseObject, error) {
	accounts, err := s.auth.Accounts(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListAccounts200JSONResponse(each(accounts, func(a auth.Account) api.Account {
		return api.Account{
			Id: a.ID, Username: a.Username, Admin: a.Admin, Blocked: a.Blocked, CreatedAt: a.CreatedAt,
			InvitedBy: optional(a.InvitedBy), Lineups: a.Lineups, Sets: a.Sets, Strats: a.Strats,
		}
	})), nil
}

func (s service) ChangeAccount(ctx context.Context, request api.ChangeAccountRequestObject) (api.ChangeAccountResponseObject, error) {
	err := s.auth.ChangeAccount(ctx, request.Id, auth.AccountChange{
		Username: request.Body.Username, Admin: request.Body.Admin, Blocked: request.Body.Blocked,
	})
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return api.ChangeAccount400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, auth.ErrNotFound):
		return api.ChangeAccount404JSONResponse(accountNotFound()), nil
	case errors.Is(err, auth.ErrUsernameTaken):
		return api.ChangeAccount409JSONResponse{Code: "username_taken", Message: "This username is already taken."}, nil
	case errors.Is(err, auth.ErrLastAdmin):
		return api.ChangeAccount409JSONResponse(lastAdmin()), nil
	case err != nil:
		return nil, err
	}
	if valueOr(request.Body.Blocked, false) {
		s.live.Disconnect(request.Id)
	}
	return api.ChangeAccount204Response{}, nil
}

func (s service) DeleteAccount(ctx context.Context, request api.DeleteAccountRequestObject) (api.DeleteAccountResponseObject, error) {
	// Nothing may be deleted because of a mistake in the request.
	recipient := uuid.NullUUID{UUID: valueOr(request.Params.Recipient, uuid.Nil), Valid: request.Params.Recipient != nil}
	if !request.Params.Content.Valid() || recipient.Valid != (request.Params.Content == api.Transfer) {
		return api.DeleteAccount400JSONResponse{Code: "invalid_request", Message: "Either transfer the content to a recipient or delete it."}, nil
	}
	left, err := s.auth.DeleteAccount(ctx, request.Id, recipient)
	switch {
	case errors.Is(err, auth.ErrInvalidRecipient):
		return api.DeleteAccount400JSONResponse{Code: "invalid_recipient", Message: "The content can only go to another account that exists."}, nil
	case errors.Is(err, auth.ErrNotFound):
		return api.DeleteAccount404JSONResponse(accountNotFound()), nil
	case errors.Is(err, auth.ErrLastAdmin):
		return api.DeleteAccount409JSONResponse(lastAdmin()), nil
	case err != nil:
		return nil, err
	}
	s.lineups.RemoveFiles(ctx, left.Files)
	// Whoever presented them is gone.
	for _, strat := range left.Strats {
		s.live.End(strat)
	}
	s.live.Disconnect(request.Id)
	return api.DeleteAccount204Response{}, nil
}

func (s service) CreatePasswordReset(ctx context.Context, request api.CreatePasswordResetRequestObject) (api.CreatePasswordResetResponseObject, error) {
	reset, err := s.auth.CreatePasswordReset(ctx, request.Id)
	switch {
	case errors.Is(err, auth.ErrNotFound):
		return api.CreatePasswordReset404JSONResponse(accountNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.CreatePasswordReset201JSONResponse{Token: reset.Token, ExpiresAt: reset.ExpiresAt}, nil
}

// ResetPassword is for the user who got the link, who cannot log in.
func (s service) ResetPassword(ctx context.Context, request api.ResetPasswordRequestObject) (api.ResetPasswordResponseObject, error) {
	var blocked *auth.TooManyAttemptsError
	user, err := s.auth.ResetPassword(ctx, clientFrom(ctx), request.Body.Token, request.Body.Password)
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return api.ResetPassword400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, auth.ErrInvalidReset):
		return api.ResetPassword403JSONResponse{Code: "invalid_reset", Message: "This link is incomplete, expired or already used. Ask an admin for a new one."}, nil
	case errors.As(err, &blocked):
		return api.ResetPassword429JSONResponse{Body: tooManyAttempts(blocked), Headers: api.ResetPassword429ResponseHeaders{RetryAfter: new(blocked.Seconds())}}, nil
	case err != nil:
		return nil, err
	}
	s.live.Disconnect(user)
	return api.ResetPassword204Response{}, nil
}

func (s service) ListInvitations(ctx context.Context, _ api.ListInvitationsRequestObject) (api.ListInvitationsResponseObject, error) {
	invitations, err := s.auth.Invitations(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListInvitations200JSONResponse(each(invitations, func(i auth.IssuedInvitation) api.IssuedInvitation {
		return api.IssuedInvitation{
			Id: i.ID, Status: api.IssuedInvitationStatus(i.Status), CreatedBy: optional(i.CreatedBy), UsedBy: optional(i.UsedBy),
			CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt,
		}
	})), nil
}

func (s service) RevokeInvitation(ctx context.Context, request api.RevokeInvitationRequestObject) (api.RevokeInvitationResponseObject, error) {
	err := s.auth.RevokeInvitation(ctx, request.Id)
	switch {
	case errors.Is(err, auth.ErrNotFound):
		return api.RevokeInvitation404JSONResponse{Code: "not_found", Message: "This invitation is not open any more."}, nil
	case err != nil:
		return nil, err
	}
	return api.RevokeInvitation204Response{}, nil
}

func (s service) ListAllDemos(ctx context.Context, _ api.ListAllDemosRequestObject) (api.ListAllDemosResponseObject, error) {
	list, err := s.demos.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListAllDemos200JSONResponse(each(list, func(d demos.OwnedImport) api.OwnedDemo {
		demo := toAPIDemo(d.Import)
		return api.OwnedDemo{
			Id: demo.Id, Owner: d.Owner, FileName: demo.FileName, Size: demo.Size,
			Status: demo.Status, Problem: demo.Problem, CreatedAt: demo.CreatedAt,
		}
	})), nil
}

func (s service) DeleteAnyDemo(ctx context.Context, request api.DeleteAnyDemoRequestObject) (api.DeleteAnyDemoResponseObject, error) {
	err := s.demos.DeleteAny(ctx, request.Id)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.DeleteAnyDemo404JSONResponse{Code: "not_found", Message: "There is no demo with this id."}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteAnyDemo204Response{}, nil
}

func (s service) GetStorage(ctx context.Context, _ api.GetStorageRequestObject) (api.GetStorageResponseObject, error) {
	used, err := s.usage.Measure(ctx)
	if err != nil {
		return nil, err
	}
	return api.GetStorage200JSONResponse{Screenshots: used.Screenshots, Demos: used.Demos, Database: used.Database}, nil
}

func (s service) ListMapPool(ctx context.Context, _ api.ListMapPoolRequestObject) (api.ListMapPoolResponseObject, error) {
	pool, err := s.maps.Pool(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListMapPool200JSONResponse(each(pool, func(m maps.PoolEntry) api.PoolMap {
		return api.PoolMap{Id: m.ID, Slug: m.Slug, Name: m.Name, Active: m.Active}
	})), nil
}

func (s service) SetMapActive(ctx context.Context, request api.SetMapActiveRequestObject) (api.SetMapActiveResponseObject, error) {
	err := s.maps.SetActive(ctx, request.Id, request.Body.Active)
	switch {
	case errors.Is(err, maps.ErrNotFound):
		return api.SetMapActive404JSONResponse{Code: "not_found", Message: "There is no map with this id."}, nil
	case err != nil:
		return nil, err
	}
	return api.SetMapActive204Response{}, nil
}

func (s service) ListAllTags(ctx context.Context, _ api.ListAllTagsRequestObject) (api.ListAllTagsResponseObject, error) {
	tags, err := s.lineups.AllTags(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListAllTags200JSONResponse(each(tags, func(t lineups.TagUsage) api.TagUsage {
		return api.TagUsage{Id: t.ID, Name: t.Name, Lineups: t.Lineups}
	})), nil
}

func (s service) RenameTag(ctx context.Context, request api.RenameTagRequestObject) (api.RenameTagResponseObject, error) {
	err := s.lineups.RenameTag(ctx, request.Id, request.Body.Name, valueOr(request.Body.Merge, false))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.RenameTag400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.RenameTag404JSONResponse(tagNotFound()), nil
	case errors.Is(err, lineups.ErrTagExists):
		return api.RenameTag409JSONResponse{Code: "tag_exists", Message: "There is already a tag with this name."}, nil
	case err != nil:
		return nil, err
	}
	return api.RenameTag204Response{}, nil
}

func (s service) DeleteTag(ctx context.Context, request api.DeleteTagRequestObject) (api.DeleteTagResponseObject, error) {
	err := s.lineups.DeleteTag(ctx, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.DeleteTag404JSONResponse(tagNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.DeleteTag204Response{}, nil
}

func accountNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no account with this id."}
}

func lastAdmin() api.Error {
	return api.Error{Code: "last_admin", Message: "This is the last admin who can log in. Make somebody else an admin first."}
}

func tagNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no tag with this id."}
}
