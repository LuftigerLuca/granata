package server

import (
	"context"
	"errors"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/teams"
)

func (s service) ListTeams(ctx context.Context, request api.ListTeamsRequestObject) (api.ListTeamsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListTeams401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	list, err := s.teams.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	body := make(api.ListTeams200JSONResponse, len(list))
	for i, t := range list {
		body[i] = toAPITeam(t)
	}
	return body, nil
}

func (s service) CreateTeam(ctx context.Context, request api.CreateTeamRequestObject) (api.CreateTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	team, err := s.teams.Create(ctx, user.ID, request.Body.Name)
	switch {
	case errors.Is(err, teams.ErrInvalidInput):
		return api.CreateTeam400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateTeam201JSONResponse(toAPITeam(team)), nil
}

func (s service) GetTeam(ctx context.Context, request api.GetTeamRequestObject) (api.GetTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	team, list, err := s.teams.Get(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, teams.ErrNotFound):
		return api.GetTeam404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	members := make([]api.TeamMember, len(list))
	for i, m := range list {
		members[i] = toAPIMember(m)
	}
	return api.GetTeam200JSONResponse{Team: toAPITeam(team), Members: members}, nil
}

func (s service) UpdateTeam(ctx context.Context, request api.UpdateTeamRequestObject) (api.UpdateTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.teams.Rename(ctx, user.ID, request.Id, request.Body.Name)
	switch {
	case errors.Is(err, teams.ErrInvalidInput):
		return api.UpdateTeam400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrForbidden):
		return api.UpdateTeam403JSONResponse{Code: "forbidden", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrNotFound):
		return api.UpdateTeam404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.UpdateTeam204Response{}, nil
}

func (s service) DeleteTeam(ctx context.Context, request api.DeleteTeamRequestObject) (api.DeleteTeamResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteTeam401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.teams.Delete(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, teams.ErrForbidden):
		return api.DeleteTeam403JSONResponse{Code: "forbidden", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrNotFound):
		return api.DeleteTeam404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteTeam204Response{}, nil
}

func (s service) AddTeamMember(ctx context.Context, request api.AddTeamMemberRequestObject) (api.AddTeamMemberResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.AddTeamMember401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	member, err := s.teams.AddMember(ctx, user.ID, request.Id, request.Body.Username, dbgen.TeamRole(request.Body.Role))
	switch {
	case errors.Is(err, teams.ErrInvalidInput):
		return api.AddTeamMember400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrForbidden):
		return api.AddTeamMember403JSONResponse{Code: "forbidden", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrNotFound):
		return api.AddTeamMember404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrUnknownUser):
		return api.AddTeamMember404JSONResponse{Code: "unknown_user", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrAlreadyMember):
		return api.AddTeamMember409JSONResponse{Code: "already_member", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrFull):
		return api.AddTeamMember409JSONResponse{Code: "too_many_members", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.AddTeamMember201JSONResponse(toAPIMember(member)), nil
}

func (s service) UpdateTeamMember(ctx context.Context, request api.UpdateTeamMemberRequestObject) (api.UpdateTeamMemberResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateTeamMember401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.teams.SetRole(ctx, user.ID, request.Id, request.UserId, dbgen.TeamRole(request.Body.Role))
	switch {
	case errors.Is(err, teams.ErrInvalidInput):
		return api.UpdateTeamMember400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrForbidden):
		return api.UpdateTeamMember403JSONResponse{Code: "forbidden", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrNotFound):
		return api.UpdateTeamMember404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrOwner):
		return api.UpdateTeamMember409JSONResponse{Code: "team_owner", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.UpdateTeamMember204Response{}, nil
}

func (s service) RemoveTeamMember(ctx context.Context, request api.RemoveTeamMemberRequestObject) (api.RemoveTeamMemberResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.RemoveTeamMember401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.teams.RemoveMember(ctx, user.ID, request.Id, request.UserId)
	switch {
	case errors.Is(err, teams.ErrForbidden):
		return api.RemoveTeamMember403JSONResponse{Code: "forbidden", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrNotFound):
		return api.RemoveTeamMember404JSONResponse{Code: "not_found", Message: err.Error()}, nil
	case errors.Is(err, teams.ErrOwner):
		return api.RemoveTeamMember409JSONResponse{Code: "team_owner", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.RemoveTeamMember204Response{}, nil
}

func toAPITeam(t teams.Team) api.Team {
	return api.Team{Id: t.ID, Name: t.Name, Role: api.TeamRole(t.Role), MemberCount: t.Members, CreatedAt: t.CreatedAt}
}

func toAPIMember(m teams.Member) api.TeamMember {
	return api.TeamMember{UserId: m.ID, Username: m.Username, Role: api.TeamRole(m.Role)}
}
