package server

import (
	"context"
	"errors"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

func (s service) UpdateLineupProgress(ctx context.Context, request api.UpdateLineupProgressRequestObject) (api.UpdateLineupProgressResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateLineupProgress401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	progress, err := s.lineups.UpdateProgress(ctx, user.ID, request.Id, lineups.ProgressChange{
		Status:   (*dbgen.LearningStatus)(request.Body.Status),
		Favorite: request.Body.Favorite,
	})
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.UpdateLineupProgress400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.UpdateLineupProgress404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.UpdateLineupProgress200JSONResponse(toAPIProgress(progress)), nil
}

func toAPIProgress(p lineups.Progress) api.LineupProgress {
	progress := api.LineupProgress{Status: api.LearningStatus(p.Status), Favorite: p.Favorite}
	if !p.DueOn.IsZero() {
		progress.DueOn = &openapi_types.Date{Time: p.DueOn}
	}
	return progress
}
