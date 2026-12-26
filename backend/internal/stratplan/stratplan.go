// Package stratplan is the plan of a strat: its format in the database and the rules for it.
// The JSON names are the stored format, so changing one needs a migration.
package stratplan

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// The limits of a plan. The frontend has them too (src/lib/strats/schema.ts).
const (
	MaxPlayers    = 5
	MaxPhases     = 20
	MaxPathPoints = 100
	// MaxThrows is for each player in a phase.
	MaxThrows  = 10
	MaxEnemies = 10

	maxPlayerName = 40
	maxPhaseName  = 60
	maxPhaseNote  = 1000
	maxMoveNote   = 300
	maxEnemyText  = 100
	maxCoordinate = 100000.0
)

// ErrInvalid means that a plan does not meet the rules; the error text says which.
var ErrInvalid = errors.New("invalid plan")

// Plan says who does what, phase by phase.
type Plan struct {
	Players []Player `json:"players"`
	Phases  []Phase  `json:"phases"`
}

// Player is one of the team. The phases refer to the slot, which is 1 to MaxPlayers.
type Player struct {
	Slot int    `json:"slot"`
	Name string `json:"name"`
}

// Phase is a step of the strat.
type Phase struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Note    string    `json:"note"`
	Moves   []Move    `json:"moves"`
	Throws  []Throw   `json:"throws"`
	Enemies []Enemy   `json:"enemies"`
	Bomb    Bomb      `json:"bomb"`
}

// Point is a place on the radar: game coordinates and the slug of a layer.
type Point struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Layer string  `json:"layer"`
}

// Move is what a player does in a phase besides throwing. The path does not repeat where the
// player already stands from the phases before.
type Move struct {
	Slot int     `json:"slot"`
	Note string  `json:"note"`
	Path []Point `json:"path"`
	// View is the yaw in degrees at the end, nil when it does not matter.
	View *float64 `json:"view,omitempty"`
}

// Throw is a grenade of a player. With a lineup, the type and the places are a copy of it, which
// is what stays when the lineup is deleted.
type Throw struct {
	ID          uuid.UUID     `json:"id"`
	Slot        int           `json:"slot"`
	GrenadeType string        `json:"grenadeType"`
	From        Point         `json:"from"`
	To          Point         `json:"to"`
	LineupID    uuid.NullUUID `json:"lineupId"`
	// LineupTitle is only filled when a plan is read, never stored.
	LineupTitle string `json:"-"`
}

// Enemy is a place where an enemy is expected.
type Enemy struct {
	ID       uuid.UUID `json:"id"`
	Position Point     `json:"position"`
	Text     string    `json:"text"`
}

// Bomb says who carries the bomb and where it is planted.
type Bomb struct {
	// Carrier is the slot of a player, nil when nobody has it.
	Carrier *int   `json:"carrier,omitempty"`
	Planted *Point `json:"planted,omitempty"`
}

// New is the plan that a strat starts with: a full team and one empty phase.
func New() Plan {
	players := make([]Player, MaxPlayers)
	for i := range players {
		players[i].Slot = i + 1
	}
	return Plan{Players: players, Phases: []Phase{{ID: uuid.New()}}}
}

// LineupIDs returns the lineups that the plan names, each once.
func (p Plan) LineupIDs() []uuid.UUID {
	ids := []uuid.UUID{}
	seen := map[uuid.UUID]bool{}
	for _, phase := range p.Phases {
		for _, t := range phase.Throws {
			if id := t.LineupID; id.Valid && !seen[id.UUID] {
				seen[id.UUID] = true
				ids = append(ids, id.UUID)
			}
		}
	}
	return ids
}

// Lineup is what a throw takes over from its lineup.
type Lineup struct {
	Title       string
	GrenadeType string
	From, To    Point
}

// UseLineups brings the throws up to date with their lineups. A throw whose lineup is not in the
// map, because it was deleted, stays as a throw without one.
func (p Plan) UseLineups(lineups map[uuid.UUID]Lineup) {
	for _, phase := range p.Phases {
		for i := range phase.Throws {
			t := &phase.Throws[i]
			l, ok := lineups[t.LineupID.UUID]
			if !ok {
				t.LineupID = uuid.NullUUID{}
				continue
			}
			t.LineupTitle, t.GrenadeType, t.From, t.To = l.Title, l.GrenadeType, l.From, l.To
		}
	}
}

// Validate checks the plan against the rules. layers are the slugs of the layers of the map and
// isGrenade says which types of grenades there are.
func (p Plan) Validate(layers []string, isGrenade func(string) bool) error {
	v := validator{slots: map[int]bool{}, layers: map[string]bool{}, ids: map[uuid.UUID]bool{}, isGrenade: isGrenade}
	for _, l := range layers {
		v.layers[l] = true
	}
	for _, player := range p.Players {
		if player.Slot < 1 || player.Slot > MaxPlayers || v.slots[player.Slot] {
			return invalid("every player needs a slot of their own between 1 and %d", MaxPlayers)
		}
		v.slots[player.Slot] = true
		if err := text("the name of a player", player.Name, maxPlayerName); err != nil {
			return err
		}
	}
	if len(p.Phases) == 0 || len(p.Phases) > MaxPhases {
		return invalid("a strat needs between 1 and %d phases", MaxPhases)
	}
	for i, phase := range p.Phases {
		if err := v.phase(phase); err != nil {
			return fmt.Errorf("phase %d: %w", i+1, err)
		}
	}
	return nil
}

type validator struct {
	slots     map[int]bool
	layers    map[string]bool
	ids       map[uuid.UUID]bool
	isGrenade func(string) bool
}

func (v validator) phase(p Phase) error {
	if len(p.Enemies) > MaxEnemies {
		return invalid("at most %d enemies fit into a phase", MaxEnemies)
	}
	errs := []error{
		v.id(p.ID),
		text("the name of a phase", p.Name, maxPhaseName),
		text("the note of a phase", p.Note, maxPhaseNote),
	}
	moved := map[int]bool{}
	for _, m := range p.Moves {
		if moved[m.Slot] {
			errs = append(errs, invalid("a player can only have one path"))
		}
		moved[m.Slot] = true
		errs = append(errs, v.move(m))
	}
	throws := map[int]int{}
	for _, t := range p.Throws {
		throws[t.Slot]++
		if throws[t.Slot] > MaxThrows {
			errs = append(errs, invalid("a player can throw at most %d grenades", MaxThrows))
		}
		if !v.isGrenade(t.GrenadeType) {
			errs = append(errs, invalid("unknown grenade type %q", t.GrenadeType))
		}
		errs = append(errs, v.id(t.ID), v.slot(t.Slot), v.point(t.From), v.point(t.To))
	}
	for _, e := range p.Enemies {
		errs = append(errs, v.id(e.ID), v.point(e.Position), text("the text of an enemy", e.Text, maxEnemyText))
	}
	if p.Bomb.Carrier != nil {
		errs = append(errs, v.slot(*p.Bomb.Carrier))
	}
	if p.Bomb.Planted != nil {
		errs = append(errs, v.point(*p.Bomb.Planted))
	}
	return first(errs)
}

func (v validator) move(m Move) error {
	if len(m.Path) > MaxPathPoints {
		return invalid("a path can have at most %d points", MaxPathPoints)
	}
	errs := []error{v.slot(m.Slot), text("the note of a player", m.Note, maxMoveNote)}
	for _, p := range m.Path {
		errs = append(errs, v.point(p))
	}
	if m.View != nil && !(*m.View >= -180 && *m.View <= 180) {
		errs = append(errs, invalid("the view must be between -180 and 180 degrees"))
	}
	return first(errs)
}

func (v validator) id(id uuid.UUID) error {
	if v.ids[id] {
		return invalid("the id %s is used twice", id)
	}
	v.ids[id] = true
	return nil
}

func (v validator) slot(slot int) error {
	if !v.slots[slot] {
		return invalid("there is no player with the slot %d", slot)
	}
	return nil
}

func (v validator) point(p Point) error {
	for _, c := range []float64{p.X, p.Y} {
		if !(c >= -maxCoordinate && c <= maxCoordinate) {
			return invalid("coordinates must be numbers between -%d and %d", int(maxCoordinate), int(maxCoordinate))
		}
	}
	if !v.layers[p.Layer] {
		return invalid("the map has no layer %q", p.Layer)
	}
	return nil
}

func text(what, s string, limit int) error {
	if utf8.RuneCountInString(s) > limit {
		return invalid("%s must have at most %d characters", what, limit)
	}
	// PostgreSQL cannot store a zero byte, not even in JSON.
	if !utf8.ValidString(s) || strings.Contains(s, "\x00") {
		return invalid("%s must be valid text", what)
	}
	return nil
}

// first returns the first error in the list that is one.
func first(errs []error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}
