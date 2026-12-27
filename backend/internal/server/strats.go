package server

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

func (s service) ListStrats(ctx context.Context, request api.ListStratsRequestObject) (api.ListStratsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListStrats401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	list, err := s.strats.List(ctx, user.Access(), strats.Filter{
		Map: valueOr(request.Params.Map, ""), Side: dbgen.TeamSide(valueOr(request.Params.Side, "")),
	})
	switch {
	case errors.Is(err, strats.ErrInvalidInput):
		return api.ListStrats400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	body := make(api.ListStrats200JSONResponse, len(list))
	for i, strat := range list {
		body[i] = s.toAPIStrat(strat)
	}
	return body, nil
}

func (s service) CreateStrat(ctx context.Context, request api.CreateStratRequestObject) (api.CreateStratResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CreateStrat401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	plan := stratplan.New()
	if request.Body.Plan != nil {
		plan = toPlan(*request.Body.Plan)
	}
	strat, err := s.strats.Create(ctx, user.ID, strats.New{
		Map: request.Body.Map, Side: dbgen.TeamSide(request.Body.Side),
		Text: strats.Text{Name: request.Body.Name, Description: valueOr(request.Body.Description, "")},
	}, plan)
	switch {
	case errors.Is(err, strats.ErrInvalidInput):
		return api.CreateStrat400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateStrat201JSONResponse(s.toAPIStrat(strat)), nil
}

func (s service) GetStrat(ctx context.Context, request api.GetStratRequestObject) (api.GetStratResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetStrat401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	strat, plan, err := s.strats.Get(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, strats.ErrNotFound):
		return api.GetStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetStrat200JSONResponse{Strat: s.toAPIStrat(strat), Plan: toAPIPlan(plan)}, nil
}

func (s service) UpdateStrat(ctx context.Context, request api.UpdateStratRequestObject) (api.UpdateStratResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UpdateStrat401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	strat, plan, err := s.strats.Update(ctx, user.Access(), request.Id, strats.Update{
		Version: request.Body.Version,
		Text:    strats.Text{Name: request.Body.Name, Description: request.Body.Description},
		Plan:    toPlan(request.Body.Plan),
	})
	switch {
	case errors.Is(err, strats.ErrInvalidInput):
		return api.UpdateStrat400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, strats.ErrForbidden):
		return api.UpdateStrat403JSONResponse(stratForbidden()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.UpdateStrat404JSONResponse(stratNotFound()), nil
	case errors.Is(err, strats.ErrOutdated):
		return api.UpdateStrat409JSONResponse{Code: "outdated", Message: "This strat was changed somewhere else in the meantime."}, nil
	case err != nil:
		return nil, err
	}
	s.live.Changed(strat.ID, strat.Version)
	return api.UpdateStrat200JSONResponse{Strat: s.toAPIStrat(strat), Plan: toAPIPlan(plan)}, nil
}

func (s service) DeleteStrat(ctx context.Context, request api.DeleteStratRequestObject) (api.DeleteStratResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.DeleteStrat401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.strats.Delete(ctx, user.Access(), request.Id)
	switch {
	case errors.Is(err, strats.ErrForbidden):
		return api.DeleteStrat403JSONResponse(stratForbidden()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.DeleteStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	}
	s.live.End(request.Id)
	return api.DeleteStrat204Response{}, nil
}

func (s service) CopyStrat(ctx context.Context, request api.CopyStratRequestObject) (api.CopyStratResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CopyStrat401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	strat, err := s.strats.Copy(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, strats.ErrNotFound):
		return api.CopyStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.CopyStrat201JSONResponse(s.toAPIStrat(strat)), nil
}

func stratForbidden() api.Error {
	return api.Error{Code: "forbidden", Message: "Only the owner and admins can change this strat."}
}

func stratNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "There is no strat with this id."}
}

func (s service) toAPIStrat(strat strats.Strat) api.Strat {
	return api.Strat{
		Id: strat.ID, Map: strat.Map, Side: api.TeamSide(strat.Side), Name: strat.Name, Description: strat.Description,
		Version: strat.Version, PhaseCount: strat.PhaseCount,
		Owner: optional(strat.Owner), Editable: strat.Editable, Live: s.live.Active(strat.ID), CopiedFrom: optional(strat.CopiedFrom),
		CreatedAt: strat.CreatedAt, UpdatedAt: strat.UpdatedAt,
	}
}

// each converts every element of a list. The result is never nil, which would be null in JSON.
func each[A, B any](list []A, convert func(A) B) []B {
	out := make([]B, len(list))
	for i, v := range list {
		out[i] = convert(v)
	}
	return out
}

func toPlan(p api.StratPlan) stratplan.Plan {
	point := func(p api.StratPoint) stratplan.Point { return stratplan.Point{X: p.X, Y: p.Y, Layer: p.Layer} }
	return stratplan.Plan{
		Players: each(p.Players, func(p api.StratPlayer) stratplan.Player { return stratplan.Player{Slot: p.Slot, Name: p.Name} }),
		Phases: each(p.Phases, func(p api.StratPhase) stratplan.Phase {
			phase := stratplan.Phase{
				ID: p.Id, Name: p.Name, Note: p.Note,
				Moves: each(p.Moves, func(m api.StratMove) stratplan.Move {
					return stratplan.Move{Slot: m.Slot, Note: m.Note, Path: each(m.Path, point), View: m.View}
				}),
				Throws: each(p.Throws, func(t api.StratThrow) stratplan.Throw {
					throw := stratplan.Throw{ID: t.Id, Slot: t.Slot, GrenadeType: string(t.GrenadeType), From: point(t.From), To: point(t.To)}
					if t.LineupId != nil {
						throw.LineupID = uuid.NullUUID{UUID: *t.LineupId, Valid: true}
					}
					return throw
				}),
				Enemies: each(p.Enemies, func(e api.StratEnemy) stratplan.Enemy {
					return stratplan.Enemy{ID: e.Id, Position: point(e.Position), Text: e.Text}
				}),
				Bomb: stratplan.Bomb{Carrier: p.Bomb.Carrier},
			}
			if p.Bomb.Planted != nil {
				phase.Bomb.Planted = new(point(*p.Bomb.Planted))
			}
			return phase
		}),
	}
}

func toAPIPlan(p stratplan.Plan) api.StratPlan {
	point := func(p stratplan.Point) api.StratPoint { return api.StratPoint{X: p.X, Y: p.Y, Layer: p.Layer} }
	return api.StratPlan{
		Players: each(p.Players, func(p stratplan.Player) api.StratPlayer { return api.StratPlayer{Slot: p.Slot, Name: p.Name} }),
		Phases: each(p.Phases, func(p stratplan.Phase) api.StratPhase {
			phase := api.StratPhase{
				Id: p.ID, Name: p.Name, Note: p.Note,
				Moves: each(p.Moves, func(m stratplan.Move) api.StratMove {
					return api.StratMove{Slot: m.Slot, Note: m.Note, Path: each(m.Path, point), View: m.View}
				}),
				Throws: each(p.Throws, func(t stratplan.Throw) api.StratThrow {
					throw := api.StratThrow{
						Id: t.ID, Slot: t.Slot, GrenadeType: api.GrenadeType(t.GrenadeType), From: point(t.From), To: point(t.To),
						LineupTitle: optional(t.LineupTitle),
					}
					if t.LineupID.Valid {
						throw.LineupId = &t.LineupID.UUID
					}
					return throw
				}),
				Enemies: each(p.Enemies, func(e stratplan.Enemy) api.StratEnemy {
					return api.StratEnemy{Id: e.ID, Position: point(e.Position), Text: e.Text}
				}),
				Bomb: api.StratBomb{Carrier: p.Bomb.Carrier},
			}
			if p.Bomb.Planted != nil {
				phase.Bomb.Planted = new(point(*p.Bomb.Planted))
			}
			return phase
		}),
	}
}
