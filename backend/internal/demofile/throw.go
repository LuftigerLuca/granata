package demofile

import (
	"math"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

const (
	// historyTicks is how long the movement of a player is remembered: one second. A jump
	// throw leaves the hand well before that, so the last position on the ground is known.
	historyTicks = 64
	// speedTicks is the time over which the speed before a throw is measured.
	speedTicks = 4
	// releaseTicks is how long before a throw the weapon can say that it is a jump throw.
	releaseTicks = 18

	// Speeds in units per second. A player runs with 245 and walks with about 130.
	minWalkSpeed = 10
	minRunSpeed  = 150
	// Up to this speed a jump counts as a jump on the spot.
	minRunJumpSpeed = 60

	// fireTicks is how far the end of the flight and the start of the fire can be apart.
	fireTicks = 16
)

// Position is a position in game coordinates.
type Position struct{ X, Y, Z float64 }

func (p Position) distance(o Position) float64 {
	return math.Hypot(math.Hypot(p.X-o.X, p.Y-o.Y), p.Z-o.Z)
}

// Throw is a grenade throw with everything that a lineup needs.
type Throw struct {
	Round  int
	Tick   int
	Player string
	// PlayerID is the ID of the player in the rounds.
	PlayerID int

	GrenadeType dbgen.GrenadeType
	Side        dbgen.TeamSide
	Technique   dbgen.ThrowTechnique
	Strength    dbgen.ThrowStrength

	// Position is where the player stood. For a jump throw it is the last position on the
	// ground, because that is where the lineup starts.
	Position Position
	// Target is where the grenade went off.
	Target Position
	// Pitch and Yaw are the view angles in degrees, from -90 to 90 and from -180 to 180.
	Pitch, Yaw float64
	// Path has the start of the flight, every bounce and the end.
	Path []Position
}

// sample is the state of a player in one tick.
type sample struct {
	tick      int
	position  Position
	onGround  bool
	ducked    bool
	jumpThrow bool
	// strength is 1 for a left click, 0 for a right click and 0.5 for both. It is
	// negative when the player holds no grenade.
	strength float64
}

// remember adds a sample and forgets those that are too old.
func remember(history []sample, s sample) []sample {
	first := 0
	for first < len(history) && history[first].tick <= s.tick-historyTicks {
		first++
	}
	return append(history[first:], s)
}

// movement says how a player threw.
type movement struct {
	position  Position
	technique dbgen.ThrowTechnique
	strength  dbgen.ThrowStrength
}

// analyze derives the movement from the last second before the throw. The history ends
// with the moment of the throw.
func analyze(history []sample) movement {
	release := history[len(history)-1]
	before := history
	if len(history) > 1 {
		before = history[:len(history)-1]
	}
	last := before[len(before)-1]

	jumped := !last.onGround
	strength := 1.0
	for _, s := range history {
		if s.jumpThrow && s.tick >= release.tick-releaseTicks {
			jumped = true
		}
		if s.strength >= 0 {
			strength = s.strength
		}
	}

	m := movement{position: release.position, strength: strengthOf(strength)}
	speed := speedBefore(before)
	switch {
	case jumped:
		for _, s := range before {
			if s.onGround {
				m.position = s.position
			}
		}
		m.technique = dbgen.ThrowTechniqueJump
		if speed >= minRunJumpSpeed {
			m.technique = dbgen.ThrowTechniqueRunJump
		}
	case speed >= minRunSpeed:
		m.technique = dbgen.ThrowTechniqueRun
	case speed >= minWalkSpeed:
		m.technique = dbgen.ThrowTechniqueWalk
	case last.ducked:
		m.technique = dbgen.ThrowTechniqueCrouch
	default:
		m.technique = dbgen.ThrowTechniqueStanding
	}
	return m
}

// speedBefore returns the horizontal speed at the end of the history.
func speedBefore(history []sample) float64 {
	last := history[len(history)-1]
	for i := len(history) - 1; i >= 0; i-- {
		earlier := history[i]
		if ticks := last.tick - earlier.tick; ticks >= speedTicks {
			distance := math.Hypot(last.position.X-earlier.position.X, last.position.Y-earlier.position.Y)
			return distance / float64(ticks) * TicksPerSecond
		}
	}
	return 0
}

// strengthOf returns the nearest mouse button. A few throws are in between, when a button
// was pressed or released in the last moment.
func strengthOf(value float64) dbgen.ThrowStrength {
	switch {
	case value < 0.25:
		return dbgen.ThrowStrengthRightClick
	case value < 0.75:
		return dbgen.ThrowStrengthBothClicks
	default:
		return dbgen.ThrowStrengthLeftClick
	}
}

// normalizeAngle brings an angle in degrees into the range from -180 to 180.
func normalizeAngle(degrees float64) float64 {
	return math.Remainder(degrees, 360)
}

// flight is a throw whose end is not known yet or that could still get a better target.
type flight struct {
	throw   Throw
	thrower any
	// endTick is when the grenade went off, or 0 while it is flying.
	endTick int
}

// end records the end of the flight, only the first time: a smoke goes off long before it
// is gone.
func (f *flight) end(tick int, target Position, path []Position) {
	if f.endTick != 0 {
		return
	}
	f.endTick, f.throw.Target, f.throw.Path = tick, target, path
}

// fire is the start of the fire of a molotov.
type fire struct {
	thrower  any
	tick     int
	position Position
}

// landed returns the throws that came to their end. For a molotov the target is the fire
// that its thrower started at that moment; without one (it burst in the air) it stays the
// end of the flight.
func landed(flights []*flight, fires []fire) []Throw {
	var throws []Throw
	for _, f := range flights {
		if f.endTick == 0 {
			continue
		}
		if f.throw.GrenadeType == dbgen.GrenadeTypeMolotov {
			nearest := math.Inf(1)
			end := f.throw.Target
			for _, start := range fires {
				distance := end.distance(start.position)
				if start.thrower == f.thrower && max(start.tick-f.endTick, f.endTick-start.tick) <= fireTicks && distance < nearest {
					nearest, f.throw.Target = distance, start.position
				}
			}
		}
		throws = append(throws, f.throw)
	}
	return throws
}
