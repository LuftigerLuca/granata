package demofile

import (
	"slices"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// trackTicks is how often the position of a player is recorded: eight times per second. A
// player runs about 30 units in that time.
const trackTicks = 8

// Round is a round of the match that the demo has to its end. All times are ticks.
type Round struct {
	// Number is the round of the match, starting with 1.
	Number int
	Start  int
	// FreezeEnd is when the players can move.
	FreezeEnd int
	End       int
	// Plant is nil when the bomb was not planted.
	Plant   *Plant
	Players []RoundPlayer
}

// Plant says when and where the bomb was planted.
type Plant struct {
	Tick     int
	Position Position
}

// RoundPlayer is what a player did in a round.
type RoundPlayer struct {
	// ID tells the players of a demo apart, because two can have the same name.
	ID   int
	Name string
	Side dbgen.TeamSide
	// Died is 0 for a player who survived.
	Died int
	// Carried has the times in which the player had the bomb.
	Carried []Span
	// Track is the way from the end of the freeze time to the end of the round or the death.
	Track []TrackPoint
}

// Span is a time from one tick to another.
type Span struct{ From, To int }

// TrackPoint is where a player was and looked at a moment. Yaw is from -180 to 180.
type TrackPoint struct {
	Tick     int
	Position Position
	Yaw      float64
}

// recorder follows a round from its start to its end.
type recorder struct {
	round Round
	// latest is the last known point of every living player, in the order of round.Players.
	latest []TrackPoint
	// carrier is the index of the player with the bomb, -1 when nobody has it.
	carrier int
}

func newRecorder(number, tick int) *recorder {
	return &recorder{round: Round{Number: number, Start: tick}, carrier: -1}
}

// playerState is a player in a frame.
type playerState struct {
	id    int
	name  string
	side  dbgen.TeamSide
	alive bool
	bomb  bool
	// point is only known for a living player.
	point TrackPoint
}

// isRunning reports whether the players can move. A round that has begun runs until it ends: with
// the last round of a match the game says at once that it is freeze time again.
func (r *recorder) isRunning(freezeTime bool) bool { return r.round.FreezeEnd != 0 || !freezeTime }

// frame records the players in a frame after the freeze time.
func (r *recorder) frame(tick int, players []playerState) {
	if r.round.FreezeEnd == 0 {
		r.round.FreezeEnd = tick
	}
	carrier := -1
	for _, state := range players {
		i := slices.IndexFunc(r.round.Players, func(p RoundPlayer) bool { return p.ID == state.id })
		if i < 0 {
			if !state.alive {
				continue // e.g. a coach
			}
			i = len(r.round.Players)
			r.round.Players = append(r.round.Players, RoundPlayer{ID: state.id, Name: state.name, Side: state.side})
			r.latest = append(r.latest, state.point)
		}
		player := &r.round.Players[i]
		switch {
		case player.Died != 0:
		case !state.alive:
			player.Died = tick
			player.finish(r.latest[i])
		default:
			r.latest[i] = state.point
			if n := len(player.Track); n == 0 || tick-player.Track[n-1].Tick >= trackTicks {
				player.Track = append(player.Track, state.point)
			}
			if state.bomb {
				carrier = i
			}
		}
	}
	r.carriedBy(carrier, tick)
}

// carriedBy records who has the bomb from now on.
func (r *recorder) carriedBy(carrier, tick int) {
	if carrier == r.carrier {
		return
	}
	if r.carrier >= 0 {
		carried := r.round.Players[r.carrier].Carried
		carried[len(carried)-1].To = tick
	}
	if carrier >= 0 {
		player := &r.round.Players[carrier]
		player.Carried = append(player.Carried, Span{From: tick})
	}
	r.carrier = carrier
}

// end returns the finished round.
func (r *recorder) end(tick int) Round {
	r.carriedBy(-1, tick)
	r.round.End = tick
	for i := range r.round.Players {
		if player := &r.round.Players[i]; player.Died == 0 {
			player.finish(r.latest[i])
		}
	}
	return r.round
}

// finish adds the last point of the way if it is not there yet.
func (p *RoundPlayer) finish(last TrackPoint) {
	if p.Track[len(p.Track)-1].Tick < last.Tick {
		p.Track = append(p.Track, last)
	}
}

// addRound adds a round. A round that was started over, e.g. from a backup, replaces the first try
// and everything after it.
func addRound(rounds []Round, r Round) []Round {
	rounds = slices.DeleteFunc(rounds, func(o Round) bool { return o.Number >= r.Number })
	return append(rounds, r)
}
