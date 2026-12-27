// Package live holds the sessions in which the owner of a strat presents it to others. They only
// exist in memory: they are short, and the backend is a single process. A restart ends them.
package live

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxSketches    = 100
	maxPoints      = 100
	maxCoordinate  = 100_000
	maxLayerLength = 64

	// ownerTimeout is how long a session goes on without its owner, who may only have reloaded
	// the page or lost the connection.
	ownerTimeout = 10 * time.Minute
)

var (
	// ErrNotLive means that nobody presents the strat (any more).
	ErrNotLive = errors.New("the strat is not live")
	// ErrForbidden means that the owner does not let guests draw.
	ErrForbidden = errors.New("guests cannot draw in this session")
	// ErrInvalidInput means that a line does not meet the rules; the error text says which.
	ErrInvalidInput = errors.New("invalid input")
)

// User is somebody in a session.
type User struct {
	ID   uuid.UUID
	Name string
	// Owner says whether the strat belongs to the user.
	Owner bool
}

// Point is a place on a layer of the map in game coordinates.
type Point struct {
	X, Y  float64
	Layer string
}

// Sketch is a line that somebody drew over a phase.
type Sketch struct {
	ID, Phase uuid.UUID
	Author    User
	Points    []Point
}

// State is what everybody in a session sees.
type State struct {
	// Version is the version of the strat.
	Version int
	// Phase is the id of the phase that the owner shows.
	Phase uuid.UUID
	// GuestsDraw says whether others than the owner can draw.
	GuestsDraw bool
	// Viewers has the names of everybody who watches, without the owner.
	Viewers  []string
	Sketches []Sketch
}

// Hub has the sessions of all strats.
type Hub struct {
	mu       sync.Mutex
	sessions map[uuid.UUID]*session
}

// session is guarded by the mutex of its hub.
type session struct {
	state   State
	ended   bool
	streams map[*Stream]struct{}
	// timeout ends the session. It only runs while the owner does not watch.
	timeout *time.Timer
}

// NewHub returns a Hub without sessions.
func NewHub() *Hub {
	return &Hub{sessions: map[uuid.UUID]*session{}}
}

// Active reports whether somebody presents the strat.
func (h *Hub) Active(strat uuid.UUID) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sessions[strat] != nil
}

// Present shows a phase of the strat to everybody. It starts a session if there is none.
func (h *Hub) Present(strat uuid.UUID, version int, phase uuid.UUID, guestsDraw bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[strat]
	if s == nil {
		s = &session{streams: map[*Stream]struct{}{}}
		s.timeout = time.AfterFunc(ownerTimeout, func() { h.abandon(strat, s) })
		h.sessions[strat] = s
	}
	s.state.Version = max(s.state.Version, version)
	s.state.Phase = phase
	s.state.GuestsDraw = guestsDraw
	s.notify()
}

// Disconnect ends the streams of a user who lost the access.
func (h *Hub) Disconnect(user uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.sessions {
		for stream := range s.streams {
			if stream.user.ID == user {
				stream.closed = true
			}
		}
		s.notify()
	}
}

// Changed tells everybody that there is a new version of the strat.
func (h *Hub) Changed(strat uuid.UUID, version int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.sessions[strat]; s != nil {
		s.state.Version = max(s.state.Version, version)
		s.notify()
	}
}

// End ends the session of the strat, if there is one.
func (h *Hub) End(strat uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.end(strat)
}

// Close ends all sessions, so that no stream keeps the server from shutting down.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for strat := range h.sessions {
		h.end(strat)
	}
}

func (h *Hub) end(strat uuid.UUID) {
	if s := h.sessions[strat]; s != nil {
		delete(h.sessions, strat)
		s.timeout.Stop()
		s.ended = true
		s.notify()
	}
}

// abandon ends a session whose owner did not come back.
func (h *Hub) abandon(strat uuid.UUID, s *session) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// The owner can come back, or start another session, just when the time is up.
	if h.sessions[strat] == s && !s.hasOwner() {
		h.end(strat)
	}
}

// Draw adds a line to the session of the strat.
func (h *Hub) Draw(strat uuid.UUID, user User, phase uuid.UUID, points []Point) error {
	if err := validate(points); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[strat]
	switch {
	case s == nil:
		return ErrNotLive
	case !user.Owner && !s.state.GuestsDraw:
		return ErrForbidden
	}
	s.state.Sketches = append(s.state.Sketches, Sketch{ID: uuid.New(), Phase: phase, Author: user, Points: points})
	if len(s.state.Sketches) > maxSketches {
		s.state.Sketches = s.state.Sketches[1:]
	}
	s.notify()
	return nil
}

// Clear removes the lines of the user, or all of them for the owner.
func (h *Hub) Clear(strat uuid.UUID, user User) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[strat]
	if s == nil {
		return ErrNotLive
	}
	s.state.Sketches = slices.DeleteFunc(s.state.Sketches, func(sketch Sketch) bool {
		return user.Owner || sketch.Author.ID == user.ID
	})
	s.notify()
	return nil
}

// Watch lets the user follow the session of the strat until the stream is closed.
func (h *Hub) Watch(strat uuid.UUID, user User) *Stream {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[strat]
	if s == nil {
		s = &session{ended: true, streams: map[*Stream]struct{}{}}
	}
	stream := &Stream{hub: h, session: s, user: user, changed: make(chan struct{}, 1)}
	s.streams[stream] = struct{}{}
	if user.Owner && !s.ended {
		s.timeout.Stop()
	}
	s.notify()
	return stream
}

// notify wakes up every stream. One that is still busy only gets the latest state afterwards.
func (s *session) notify() {
	for stream := range s.streams {
		select {
		case stream.changed <- struct{}{}:
		default:
		}
	}
}

func (s *session) hasOwner() bool {
	for stream := range s.streams {
		if stream.user.Owner {
			return true
		}
	}
	return false
}

func (s *session) viewers() []string {
	names := []string{}
	for stream := range s.streams {
		if !stream.user.Owner {
			names = append(names, stream.user.Name)
		}
	}
	slices.Sort(names)
	// Somebody can watch in more than one tab.
	return slices.Compact(names)
}

// Stream is the connection of a user to a session.
type Stream struct {
	hub     *Hub
	session *session
	user    User
	changed chan struct{}
	// closed is guarded by the mutex of the hub.
	closed bool
}

// Next waits for a change and returns the state after it. The first call returns right away.
// It returns ErrNotLive when the session is over for the user.
func (s *Stream) Next(ctx context.Context) (State, error) {
	select {
	case <-s.changed:
	case <-ctx.Done():
		return State{}, ctx.Err()
	}
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	if s.session.ended || s.closed {
		return State{}, ErrNotLive
	}
	state := s.session.state
	state.Sketches = slices.Clone(state.Sketches)
	state.Viewers = s.session.viewers()
	return state, nil
}

// Close leaves the session.
func (s *Stream) Close() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	delete(s.session.streams, s)
	if s.user.Owner && !s.session.ended && !s.session.hasOwner() {
		s.session.timeout.Reset(ownerTimeout)
	}
	s.session.notify()
}

func validate(points []Point) error {
	if len(points) < 2 || len(points) > maxPoints {
		return fmt.Errorf("%w: a line needs 2 to %d points", ErrInvalidInput, maxPoints)
	}
	for _, p := range points {
		if math.Abs(p.X) > maxCoordinate || math.Abs(p.Y) > maxCoordinate {
			return fmt.Errorf("%w: a coordinate must be between -%d and %d", ErrInvalidInput, maxCoordinate, maxCoordinate)
		}
		if utf8.RuneCountInString(p.Layer) > maxLayerLength {
			return fmt.Errorf("%w: the name of a layer must have at most %d characters", ErrInvalidInput, maxLayerLength)
		}
	}
	return nil
}
