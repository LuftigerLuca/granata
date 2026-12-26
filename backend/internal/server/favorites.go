package server

import (
	"context"
	"errors"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

func (s service) SetLineupFavorite(ctx context.Context, request api.SetLineupFavoriteRequestObject) (api.SetLineupFavoriteResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.SetLineupFavorite401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.SetFavorite(ctx, user.ID, request.Id, request.Body.Favorite)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.SetLineupFavorite404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.SetLineupFavorite204Response{}, nil
}
