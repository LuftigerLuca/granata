package server

import (
	"context"
	"errors"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

func (s service) ListSets(ctx context.Context, request api.ListSetsRequestObject) (api.ListSetsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListSets401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	sets, err := s.lineups.ListSets(ctx, user.Access())
	if err != nil {
		return nil, err
	}
	body := make(api.ListSets200JSONResponse, 0, len(sets))
	for _, set := range sets {
		body = append(body, toAPISet(set))
	}
	return body, nil
}

func (s service) CreateSet(ctx context.Context, request api.CreateSetRequestObject) (api.CreateSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	set, err := s.lineups.CreateSet(ctx, user.ID, request.Body.Map, lineups.SetInput{
		Name: request.Body.Name, Description: valueOr(request.Body.Description, ""),
	})
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.CreateSet400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateSet201JSONResponse(toAPISet(set)), nil
}

func (s service) GetSet(ctx context.Context, request api.GetSetRequestObject) (api.GetSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	set, list, err := s.lineups.GetSet(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSet200JSONResponse{Set: toAPISet(set), Lineups: toAPILineups(list)}, nil
}

func (s service) UpdateSet(ctx context.Context, request api.UpdateSetRequestObject) (api.UpdateSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	set, err := s.lineups.UpdateSet(ctx, user.Access(), request.Id, lineups.SetInput{
		Name: request.Body.Name, Description: valueOr(request.Body.Description, ""),
	})
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.UpdateSet400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrForbidden):
		return api.UpdateSet403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.UpdateSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.UpdateSet200JSONResponse(toAPISet(set)), nil
}

func (s service) DeleteSet(ctx context.Context, request api.DeleteSetRequestObject) (api.DeleteSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.DeleteSet(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.DeleteSet403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.DeleteSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.DeleteSet204Response{}, nil
}

func (s service) SortSet(ctx context.Context, request api.SortSetRequestObject) (api.SortSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.SortSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.SortSet(ctx, user.Access(), request.Id, request.Body.LineupIds)
	switch {
	case errors.Is(err, lineups.ErrInvalidInput):
		return api.SortSet400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrForbidden):
		return api.SortSet403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.SortSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.SortSet204Response{}, nil
}

func (s service) AddSetLineup(ctx context.Context, request api.AddSetLineupRequestObject) (api.AddSetLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.AddSetLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.AddToSet(ctx, user.Access(), request.Id, request.LineupId)
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.AddSetLineup403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.AddSetLineup404JSONResponse{Code: "not_found", Message: "There is no set or no lineup with this id."}, nil
	case errors.Is(err, lineups.ErrSetFull):
		return api.AddSetLineup409JSONResponse{Code: "too_many_lineups", Message: err.Error()}, nil
	case errors.Is(err, lineups.ErrOtherMap):
		return api.AddSetLineup409JSONResponse{Code: "other_map", Message: "This lineup is on another map than the set."}, nil
	case err != nil:
		return nil, err
	}
	return api.AddSetLineup204Response{}, nil
}

func (s service) RemoveSetLineup(ctx context.Context, request api.RemoveSetLineupRequestObject) (api.RemoveSetLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.RemoveSetLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.RemoveFromSet(ctx, user.Access(), request.Id, request.LineupId)
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.RemoveSetLineup403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.RemoveSetLineup404JSONResponse{Code: "not_found", Message: "There is no set with this id, or the lineup is not in it."}, nil
	case err != nil:
		return nil, err
	}
	return api.RemoveSetLineup204Response{}, nil
}

func setForbidden() api.Error {
	return api.Error{Code: "forbidden", Message: "Only the owner and admins can change this set."}
}

func setNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no set with this id."}
}

func toAPISet(set lineups.Set) api.LineupSet {
	return api.LineupSet{
		Id:          set.ID,
		Map:         set.Map,
		Name:        set.Name,
		Description: set.Description,
		LineupCount: set.LineupCount,
		Owner:       optional(set.Owner),
		Editable:    set.Editable,
		CopiedFrom:  optional(set.CopiedFrom),
		CreatedAt:   set.CreatedAt,
		UpdatedAt:   set.UpdatedAt,
	}
}
