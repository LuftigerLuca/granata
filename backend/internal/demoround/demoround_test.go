package demoround

import (
	"math"
	"reflect"
	"testing"
)

// run is a track along x with a point every 8 ticks, changed by change.
func run(points int, change func(i int, p *Point)) []Point {
	track := make([]Point, points)
	for i := range track {
		track[i] = Point{Tick: 100 + 8*i, X: 30 * float64(i), Layer: "default"}
		if change != nil {
			change(i, &track[i])
		}
	}
	return track
}

func ticks(path []Point) []int {
	var ticks []int
	for _, p := range path {
		ticks = append(ticks, (p.Tick-100)/8)
	}
	return ticks
}

func TestSimplify(t *testing.T) {
	for name, tc := range map[string]struct {
		track []Point
		want  []int // the points that are left
	}{
		"nothing":      {nil, nil},
		"one point":    {run(1, nil), []int{0}},
		"a straight":   {run(20, nil), []int{0, 19}},
		"a small sway": {run(20, func(i int, p *Point) { p.Y = float64(i % 2 * 10) }), []int{0, 19}},
		"a corner":     {run(20, func(i int, p *Point) { p.Y = 30 * max(0, float64(i-10)) }), []int{0, 10, 19}},
		// Seen from above it is a straight, but the player waited.
		"a stop":        {run(20, func(i int, p *Point) { p.X = 30 * float64(min(i, 10)) }), []int{0, 10, 19}},
		"a look around": {run(20, func(i int, p *Point) { p.X, p.Yaw = 0, 90*float64(i/10) }), []int{0, 9, 10, 19}},
		// 170 to -170 degrees are 20 and not 340.
		"across 180 degrees":           {run(20, func(i int, p *Point) { p.Yaw = math.Remainder(170+float64(i), 360) }), []int{0, 19}},
		"another level":                {run(20, func(i int, p *Point) { p.Layer = map[bool]string{true: "default", false: "lower"}[i < 10] }), []int{0, 9, 10, 19}},
		"a jump to another level":      {run(20, func(i int, p *Point) { p.Layer = map[bool]string{true: "lower", false: "default"}[i > 7 && i < 11] }), []int{0, 19}},
		"half a second on another one": {run(20, func(i int, p *Point) { p.Layer = map[bool]string{true: "lower", false: "default"}[i > 7 && i < 12] }), []int{0, 7, 8, 11, 12, 19}},
		"the start on another level":   {run(20, func(i int, p *Point) { p.Layer = map[bool]string{true: "lower", false: "default"}[i < 2] }), []int{0, 1, 2, 19}},
	} {
		if got := ticks(Simplify(tc.track)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v are left, want %v", name, got, tc.want)
		}
	}
}

func TestSimplifyRoundsAndKeepsTheTrack(t *testing.T) {
	track := []Point{{Tick: 1, X: 1.6, Y: -2.4, Yaw: 89.7, Layer: "default"}}
	if got := Simplify(track)[0]; got != (Point{Tick: 1, X: 2, Y: -2, Yaw: 90, Layer: "default"}) || track[0].X != 1.6 {
		t.Errorf("Simplify() = %+v, the track is now %+v", got, track[0])
	}
}
