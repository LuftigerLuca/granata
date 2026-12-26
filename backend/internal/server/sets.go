package server

import (
	"context"
	"errors"

	"github.com/google/uuid"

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
	sets, err := s.lineups.ListSets(ctx, user.ID)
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
	set, err := s.lineups.CreateSet(ctx, user.ID, toSetInput(*request.Body))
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
	set, list, err := s.lineups.GetSet(ctx, user.ID, request.Id)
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
	set, err := s.lineups.UpdateSet(ctx, user.ID, request.Id, toSetInput(*request.Body))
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
	err = s.lineups.DeleteSet(ctx, user.ID, request.Id)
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
	err = s.lineups.SortSet(ctx, user.ID, request.Id, request.Body.LineupIds)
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
	err = s.lineups.AddToSet(ctx, user.ID, request.Id, request.LineupId)
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.AddSetLineup403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.AddSetLineup404JSONResponse{Code: "not_found", Message: "You have no set or no lineup with this id."}, nil
	case errors.Is(err, lineups.ErrSetFull):
		return api.AddSetLineup409JSONResponse{Code: "too_many_lineups", Message: err.Error()}, nil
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
	err = s.lineups.RemoveFromSet(ctx, user.ID, request.Id, request.LineupId)
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.RemoveSetLineup403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.RemoveSetLineup404JSONResponse{Code: "not_found", Message: "You have no set with this id, or the lineup is not in it."}, nil
	case err != nil:
		return nil, err
	}
	return api.RemoveSetLineup204Response{}, nil
}

func (s service) SetSetTeam(ctx context.Context, request api.SetSetTeamRequestObject) (api.SetSetTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.SetSetTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.ShareSetWithTeam(ctx, user.ID, request.Id, uuid.NullUUID{UUID: request.Body.TeamId, Valid: true})
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.SetSetTeam403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.SetSetTeam404JSONResponse(api.Error{Code: "not_found", Message: "You have no set or no team with this id."}), nil
	case err != nil:
		return nil, err
	}
	return api.SetSetTeam204Response{}, nil
}

func (s service) UnsetSetTeam(ctx context.Context, request api.UnsetSetTeamRequestObject) (api.UnsetSetTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UnsetSetTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.ShareSetWithTeam(ctx, user.ID, request.Id, uuid.NullUUID{})
	switch {
	case errors.Is(err, lineups.ErrForbidden):
		return api.UnsetSetTeam403JSONResponse(setForbidden()), nil
	case errors.Is(err, lineups.ErrNotFound):
		return api.UnsetSetTeam404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.UnsetSetTeam204Response{}, nil
}

func setForbidden() api.Error {
	return api.Error{Code: "forbidden", Message: "You are not allowed to do this with the set."}
}

func setNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "You have no set with this id."}
}

func toSetInput(in api.LineupSetInput) lineups.SetInput {
	return lineups.SetInput{Name: in.Name, Description: valueOr(in.Description, "")}
}

func toAPISet(set lineups.Set) api.LineupSet {
	var team *api.LineupSetTeam
	if set.Team.ID != uuid.Nil {
		team = &api.LineupSetTeam{Id: set.Team.ID, Name: set.Team.Name}
	}
	return api.LineupSet{
		Id:          set.ID,
		Name:        set.Name,
		Description: set.Description,
		LineupCount: set.LineupCount,
		Owner:       optional(set.Owner),
		Team:        team,
		Editable:    set.Editable,
		CopiedFrom:  optional(set.CopiedFrom),
		CreatedAt:   set.CreatedAt,
		UpdatedAt:   set.UpdatedAt,
	}
}
