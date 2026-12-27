// Package demoround is how the players of a round of a demo are stored: the format in the
// database and the way a track of positions becomes a short path. The JSON names are the stored
// format, so changing one needs a migration.
package demoround

import "math"

const (
	// maxOffset is how far a path may be from where the player was at any moment, in game units.
	// A player is 32 units wide.
	maxOffset = 16
	// maxTurn is the same for the direction of view, in degrees.
	maxTurn = 30
	// minStay is how many ticks a player has to be on another level for it to count: half a
	// second. A jump next to the border between two levels is shorter.
	minStay = 32
)

// Player is what a player did in a round. All times are ticks of the demo.
type Player struct {
	// ID is the same as in demo_throws.player_id.
	ID   int    `json:"id"`
	Name string `json:"name"`
	Side string `json:"side"`
	// Died is nil for a player who survived.
	Died *int `json:"died,omitempty"`
	// Carried has the times in which the player had the bomb.
	Carried []Span `json:"carried,omitempty"`
	// Path starts at the end of the freeze time and ends with the death or the round. Between two
	// points the player moved evenly.
	Path []Point `json:"path"`
}

// Span is a time from one tick to another.
type Span struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Point is where a player was at a tick. Yaw is the direction of view from -180 to 180, Layer the
// slug of a layer of the map.
type Point struct {
	Tick  int     `json:"t"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Yaw   float64 `json:"yaw"`
	Layer string  `json:"layer"`
}

// Simplify leaves out the points that the ones around them tell as well: at every moment the path
// stays within maxOffset and maxTurn of the track. The points around a change of the level stay.
func Simplify(track []Point) []Point {
	track = steady(track)
	var path []Point
	for start := 0; start < len(track); {
		end := start + sameLayer(track[start:])
		path = reduce(append(path, track[start]), track[start:end])
		start = end
	}
	for i := range path {
		p := &path[i]
		p.X, p.Y, p.Yaw = math.Round(p.X), math.Round(p.Y), math.Round(p.Yaw)
	}
	return path
}

// sameLayer returns how many points from the first one on are on its level.
func sameLayer(track []Point) int {
	for i, p := range track {
		if p.Layer != track[0].Layer {
			return i
		}
	}
	return len(track)
}

// steady returns the track without short visits to another level.
func steady(track []Point) []Point {
	out := make([]Point, len(track))
	copy(out, track)
	for start := 0; start < len(out); {
		end := start + sameLayer(out[start:])
		if start > 0 && end < len(out) && out[end].Layer == out[start-1].Layer && out[end].Tick-out[start].Tick < minStay {
			for i := start; i < end; i++ {
				out[i].Layer = out[end].Layer
			}
		}
		start = end
	}
	return out
}

// reduce appends what is needed of the track after its first point, which the path already has.
func reduce(path, track []Point) []Point {
	last := len(track) - 1
	if last == 0 {
		return path
	}
	worst, index := 1.0, 0
	for i := 1; i < last; i++ {
		if e := deviation(track[0], track[last], track[i]); e > worst {
			worst, index = e, i
		}
	}
	if index == 0 {
		return append(path, track[last])
	}
	return reduce(reduce(path, track[:index+1]), track[index:])
}

// deviation says how far a player who moves evenly from a to b is from p at its moment. Above 1
// it is too far.
func deviation(a, b, p Point) float64 {
	part := float64(p.Tick-a.Tick) / float64(b.Tick-a.Tick)
	offset := math.Hypot(a.X+(b.X-a.X)*part-p.X, a.Y+(b.Y-a.Y)*part-p.Y)
	turn := math.Remainder(a.Yaw+math.Remainder(b.Yaw-a.Yaw, 360)*part-p.Yaw, 360)
	return max(offset/maxOffset, math.Abs(turn)/maxTurn)
}
