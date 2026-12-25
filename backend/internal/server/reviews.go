package server

import (
	"context"
	"errors"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

func (s service) ReviewLineup(ctx context.Context, request api.ReviewLineupRequestObject) (api.ReviewLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ReviewLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	progress, err := s.lineups.Review(ctx, user.ID, request.Id, srs.Grade(request.Body.Grade))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.ReviewLineup400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.ReviewLineup404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.ReviewLineup200JSONResponse(toAPIProgress(progress)), nil
}

func (s service) ListDueLineups(ctx context.Context, request api.ListDueLineupsRequestObject) (api.ListDueLineupsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListDueLineups401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	page, err := s.lineups.Due(ctx, user.ID, valueOr(request.Params.Limit, lineups.DefaultPageSize))
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.ListDueLineups400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.ListDueLineups200JSONResponse{Items: toAPILineups(page.Lineups), HasMore: page.HasMore}, nil
}
