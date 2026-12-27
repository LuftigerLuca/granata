package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

// heartbeat is how often a stream sends something. The Next.js server in between closes a
// connection after 30 seconds of silence.
const heartbeat = 15 * time.Second

// liveUser finds out who asks for the session of a strat, and the strat.
func (s service) liveUser(ctx context.Context, session *string, id uuid.UUID) (live.User, strats.Strat, error) {
	user, err := s.authenticate(ctx, session)
	if err != nil {
		return live.User{}, strats.Strat{}, err
	}
	return s.liveStrat(ctx, user, id)
}

func (s service) liveStrat(ctx context.Context, user auth.User, id uuid.UUID) (live.User, strats.Strat, error) {
	strat, _, err := s.strats.Get(ctx, user.Access(), id)
	return live.User{ID: user.ID, Name: user.Username, Owner: strat.Owner == ""}, strat, err
}

func (s service) WatchStrat(ctx context.Context, request api.WatchStratRequestObject) (api.WatchStratResponseObject, error) {
	// A page that is left open connects again on its own, which must not count as activity of the user.
	token := valueOr(request.Params.GranataSession, "")
	account, err := s.auth.CheckSession(ctx, token)
	var user live.User
	if err == nil {
		user, _, err = s.liveStrat(ctx, account, request.Id)
	}
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.WatchStrat401JSONResponse(unauthenticated()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.WatchStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.WatchStrat200TexteventStreamResponse{
		Body: &liveEvents{
			ctx: ctx, stream: s.live.Watch(request.Id, user), user: user,
			loggedIn: func() bool {
				_, err := s.auth.CheckSession(ctx, token)
				return err == nil
			},
		},
		Headers: api.WatchStrat200ResponseHeaders{CacheControl: new("no-cache, no-transform"), XAccelBuffering: new("no")},
	}, nil
}

func (s service) PresentStrat(ctx context.Context, request api.PresentStratRequestObject) (api.PresentStratResponseObject, error) {
	user, strat, err := s.liveUser(ctx, request.Params.GranataSession, request.Id)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.PresentStrat401JSONResponse(unauthenticated()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.PresentStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	case !user.Owner:
		return api.PresentStrat403JSONResponse(presentForbidden()), nil
	}
	s.live.Present(request.Id, strat.Version, request.Body.Phase, request.Body.GuestsDraw)
	return api.PresentStrat204Response{}, nil
}

func (s service) EndLiveStrat(ctx context.Context, request api.EndLiveStratRequestObject) (api.EndLiveStratResponseObject, error) {
	user, _, err := s.liveUser(ctx, request.Params.GranataSession, request.Id)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.EndLiveStrat401JSONResponse(unauthenticated()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.EndLiveStrat404JSONResponse(stratNotFound()), nil
	case err != nil:
		return nil, err
	case !user.Owner:
		return api.EndLiveStrat403JSONResponse(presentForbidden()), nil
	}
	s.live.End(request.Id)
	return api.EndLiveStrat204Response{}, nil
}

func (s service) SketchOnStrat(ctx context.Context, request api.SketchOnStratRequestObject) (api.SketchOnStratResponseObject, error) {
	user, _, err := s.liveUser(ctx, request.Params.GranataSession, request.Id)
	if err == nil {
		points := each(request.Body.Points, func(p api.StratPoint) live.Point { return live.Point{X: p.X, Y: p.Y, Layer: p.Layer} })
		err = s.live.Draw(request.Id, user, request.Body.Phase, points)
	}
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.SketchOnStrat401JSONResponse(unauthenticated()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.SketchOnStrat404JSONResponse(stratNotFound()), nil
	case errors.Is(err, live.ErrInvalidInput):
		return api.SketchOnStrat400JSONResponse{Code: "invalid_input", Message: err.Error()}, nil
	case errors.Is(err, live.ErrForbidden):
		return api.SketchOnStrat403JSONResponse{Code: "forbidden", Message: "Only the owner can draw right now."}, nil
	case errors.Is(err, live.ErrNotLive):
		return api.SketchOnStrat404JSONResponse(notLive()), nil
	case err != nil:
		return nil, err
	}
	return api.SketchOnStrat204Response{}, nil
}

func (s service) ClearLiveSketches(ctx context.Context, request api.ClearLiveSketchesRequestObject) (api.ClearLiveSketchesResponseObject, error) {
	user, _, err := s.liveUser(ctx, request.Params.GranataSession, request.Id)
	if err == nil {
		err = s.live.Clear(request.Id, user)
	}
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ClearLiveSketches401JSONResponse(unauthenticated()), nil
	case errors.Is(err, strats.ErrNotFound):
		return api.ClearLiveSketches404JSONResponse(stratNotFound()), nil
	case errors.Is(err, live.ErrNotLive):
		return api.ClearLiveSketches404JSONResponse(notLive()), nil
	case err != nil:
		return nil, err
	}
	return api.ClearLiveSketches204Response{}, nil
}

func presentForbidden() api.Error {
	return api.Error{Code: "forbidden", Message: "Only the owner can present this strat."}
}

func notLive() api.Error {
	return api.Error{Code: "not_live", Message: "This strat is not live any more."}
}

// liveEvents writes a session as server-sent events. Every read waits for the next event, which
// the generated handler then sends right away.
type liveEvents struct {
	ctx    context.Context
	stream *live.Stream
	user   live.User
	// loggedIn is asked with every heartbeat, because a stream can outlive a session of the user.
	loggedIn func() bool
	pending  bytes.Buffer
	ended    bool
}

func (e *liveEvents) Read(p []byte) (int, error) {
	if e.pending.Len() == 0 {
		if e.ended {
			return 0, io.EOF
		}
		e.next()
	}
	// Returns io.EOF when there is no further event.
	return e.pending.Read(p)
}

func (e *liveEvents) Close() error {
	e.stream.Close()
	return nil
}

// next waits for an event and puts it into the buffer, or nothing when the stream is over.
func (e *liveEvents) next() {
	ctx, cancel := context.WithTimeout(e.ctx, heartbeat)
	defer cancel()
	state, err := e.stream.Next(ctx)
	switch {
	case err == nil:
		// The state has nothing that JSON cannot express.
		data, _ := json.Marshal(toAPILiveSession(state, e.user))
		fmt.Fprintf(&e.pending, "data: %s\n\n", data)
	case errors.Is(err, live.ErrNotLive):
		e.ended = true
		e.pending.WriteString("event: end\ndata: {}\n\n")
	case e.ctx.Err() == nil && e.loggedIn():
		e.pending.WriteString(":\n\n")
	}
}

func toAPILiveSession(s live.State, viewer live.User) api.LiveSession {
	return api.LiveSession{
		Version: s.Version, Phase: s.Phase, GuestsDraw: s.GuestsDraw, Viewers: s.Viewers,
		Sketches: each(s.Sketches, func(sketch live.Sketch) api.LiveSketch {
			return api.LiveSketch{
				Id: sketch.ID, Phase: sketch.Phase, Author: sketch.Author.Name, Mine: sketch.Author.ID == viewer.ID,
				Points: each(sketch.Points, func(p live.Point) api.StratPoint { return api.StratPoint{X: p.X, Y: p.Y, Layer: p.Layer} }),
			}
		}),
	}
}
