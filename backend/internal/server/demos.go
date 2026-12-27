package server

import (
	"context"
	"errors"
	"io"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
)

func (s service) ListDemos(ctx context.Context, request api.ListDemosRequestObject) (api.ListDemosResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListDemos401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	list, err := s.demos.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	body := make(api.ListDemos200JSONResponse, len(list))
	for i, d := range list {
		body[i] = toAPIDemo(d)
	}
	return body, nil
}

func (s service) CreateDemo(ctx context.Context, request api.CreateDemoRequestObject) (api.CreateDemoResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateDemo401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	created, err := s.demos.Create(ctx, user.ID, request.Body.FileName, request.Body.Size)
	switch {
	case errors.Is(err, demos.ErrInvalidInput):
		return api.CreateDemo400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, demos.ErrTooMany):
		return api.CreateDemo409JSONResponse{Code: "too_many_demos", Message: err.Error()}, nil
	case errors.Is(err, demos.ErrTooLarge):
		return api.CreateDemo413JSONResponse{Code: "too_large", Message: err.Error()}, nil
	case errors.Is(err, demos.ErrNotADemo):
		return api.CreateDemo415JSONResponse{Code: "unsupported_type", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateDemo201JSONResponse(toAPIDemo(created)), nil
}

func (s service) GetDemo(ctx context.Context, request api.GetDemoRequestObject) (api.GetDemoResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetDemo401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	found, err := s.demos.Get(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.GetDemo404JSONResponse(demoNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetDemo200JSONResponse(toAPIDemo(found)), nil
}

func (s service) ListDemoThrows(ctx context.Context, request api.ListDemoThrowsRequestObject) (api.ListDemoThrowsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListDemoThrows401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	throws, err := s.demos.Throws(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.ListDemoThrows404JSONResponse(demoNotFound()), nil
	case err != nil:
		return nil, err
	}
	body := make(api.ListDemoThrows200JSONResponse, len(throws))
	for i, t := range throws {
		body[i] = api.DemoThrow{
			Id: t.ID, Round: t.Round, Player: t.Player,
			GrenadeType: api.GrenadeType(t.GrenadeType), Side: api.TeamSide(t.Side),
			Technique: api.ThrowTechnique(t.Technique), Strength: api.ThrowStrength(t.Strength),
			ThrowLayer: t.ThrowLayer, TargetLayer: t.TargetLayer,
			Throw:  api.GamePosition{X: t.Position.X, Y: t.Position.Y, Z: &t.Position.Z},
			Target: api.GamePosition{X: t.Target.X, Y: t.Target.Y, Z: &t.Target.Z},
			Pitch:  t.Pitch, Yaw: t.Yaw, Match: toAPIMatch(t.Match),
		}
	}
	return body, nil
}

func toAPIMatch(m *demos.Match) *api.LineupMatch {
	if m == nil {
		return nil
	}
	return &api.LineupMatch{
		LineupId: m.LineupID, Title: m.Title, Hit: m.Hit, Distance: m.Distance, OtherLevel: m.OtherLevel,
	}
}

func (s service) ListDemoRounds(ctx context.Context, request api.ListDemoRoundsRequestObject) (api.ListDemoRoundsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListDemoRounds401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	rounds, err := s.demos.Rounds(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.ListDemoRounds404JSONResponse(demoNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.ListDemoRounds200JSONResponse(each(rounds, toAPIRound)), nil
}

func (s service) GetDemoRound(ctx context.Context, request api.GetDemoRoundRequestObject) (api.GetDemoRoundResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetDemoRound401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	round, err := s.demos.Round(ctx, user.ID, request.Id, request.Number)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.GetDemoRound404JSONResponse{Code: "not_found", Message: "There is no such round in your demos."}, nil
	case err != nil:
		return nil, err
	}
	point := func(p demos.RoundPosition) api.StratPoint { return api.StratPoint{X: p.X, Y: p.Y, Layer: p.Layer} }
	body := api.GetDemoRound200JSONResponse{
		Round: toAPIRound(round.Round),
		Players: each(round.Players, func(p demos.RoundPlayer) api.DemoRoundPlayer {
			return api.DemoRoundPlayer{
				Id: p.ID, Name: p.Name, Side: api.TeamSide(p.Side), Died: p.Died,
				Carried: each(p.Carried, func(c demos.RoundSpan) api.DemoRoundSpan { return api.DemoRoundSpan(c) }),
				Path: each(p.Path, func(at demos.RoundPoint) api.DemoRoundPoint {
					return api.DemoRoundPoint{Time: at.Time, At: point(at.RoundPosition), Yaw: at.Yaw}
				}),
			}
		}),
		Throws: each(round.Throws, func(t demos.RoundThrow) api.DemoRoundThrow {
			return api.DemoRoundThrow{
				PlayerId: t.PlayerID, Time: t.Time, GrenadeType: api.GrenadeType(t.GrenadeType), From: point(t.From), To: point(t.To),
				Match: toAPIMatch(t.Match),
			}
		}),
	}
	if round.PlantedAt != nil {
		body.PlantedAt = new(point(*round.PlantedAt))
	}
	return body, nil
}

func (s service) AddDemoPart(ctx context.Context, request api.AddDemoPartRequestObject) (api.AddDemoPartResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.AddDemoPart401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	// A part that breaks off is an error here, so only complete parts are stored.
	data, err := io.ReadAll(io.LimitReader(request.Body, demos.MaxPartSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > demos.MaxPartSize {
		return api.AddDemoPart413JSONResponse{Code: "too_large", Message: "The part is larger than 8 MB."}, nil
	}
	changed, err := s.demos.AddPart(ctx, user.ID, request.Id, request.Params.Offset, data)
	switch {
	case errors.Is(err, demos.ErrInvalidInput):
		return api.AddDemoPart400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, demos.ErrNotFound):
		return api.AddDemoPart404JSONResponse(demoNotFound()), nil
	case errors.Is(err, demos.ErrWrongOffset):
		return api.AddDemoPart409JSONResponse{Code: "wrong_offset", Message: err.Error()}, nil
	case errors.Is(err, demos.ErrNotADemo):
		return api.AddDemoPart415JSONResponse{Code: "unsupported_type", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.AddDemoPart200JSONResponse(toAPIDemo(changed)), nil
}

func (s service) DeleteDemo(ctx context.Context, request api.DeleteDemoRequestObject) (api.DeleteDemoResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteDemo401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.demos.Delete(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, demos.ErrNotFound):
		return api.DeleteDemo404JSONResponse(demoNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.DeleteDemo204Response{}, nil
}

func toAPIDemo(d demos.Import) api.Demo {
	demo := api.Demo{
		Id: d.ID, FileName: d.FileName, Size: d.Size, Received: d.Received,
		Status: api.DemoStatus(d.Status), Rounds: d.Rounds, CreatedAt: d.CreatedAt,
	}
	if d.Problem != "" {
		demo.Problem = new(api.DemoProblem(d.Problem))
	}
	if d.Map != "" {
		demo.Map, demo.Throws = &d.Map, &d.Throws
	}
	return demo
}

func toAPIRound(r demos.Round) api.DemoRound {
	return api.DemoRound{Number: r.Number, Duration: r.Duration, Planted: r.Planted}
}

func demoNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no demo with this id."}
}
