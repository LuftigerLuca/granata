package demofile

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

func TestParseReadsTheRounds(t *testing.T) {
	demo, err := Parse(context.Background(), bytes.NewReader(readDemo(t, "inferno")))
	// The demo ends in the second round.
	if err != nil || len(demo.Rounds) != 1 {
		t.Fatalf("Parse() found %d rounds, %v, want 1", len(demo.Rounds), err)
	}
	r := demo.Rounds[0]
	if freeze, length := (r.FreezeEnd-r.Start)/TicksPerSecond, (r.End-r.FreezeEnd)/TicksPerSecond; r.Number != 1 || freeze != 26 || length != 55 {
		t.Errorf("round %d has %d seconds of freeze time and lasts %d, want round 1 with 26 and 55", r.Number, freeze, length)
	}
	if r.Plant == nil || (r.Plant.Tick-r.FreezeEnd)/TicksPerSecond != 30 || r.Plant.Position.distance(Position{224, 2685, 162}) > 1 {
		t.Fatalf("plant = %+v, want it after 30 seconds on B", r.Plant)
	}

	players, dead := map[dbgen.TeamSide]int{}, 0
	planted := false
	for _, p := range r.Players {
		players[p.Side]++
		first, last := p.Track[0], p.Track[len(p.Track)-1]
		end := r.End
		if p.Died != 0 {
			dead++
			end = p.Died
		}
		if p.Name == "" || first.Tick != r.FreezeEnd || end-last.Tick > trackTicks {
			t.Errorf("the track of %q goes from %d to %d, want %d to %d", p.Name, first.Tick, last.Tick, r.FreezeEnd, end)
		}
		for _, c := range p.Carried {
			if p.Side != dbgen.TeamSideT || c.From >= c.To {
				t.Errorf("%s of side %s had the bomb from %d to %d", p.Name, p.Side, c.From, c.To)
			}
			for _, at := range p.Track {
				if at.Tick >= c.From && at.Tick <= c.To && at.Tick >= r.Plant.Tick-trackTicks && at.Position.distance(r.Plant.Position) < 40 {
					planted = true
				}
			}
		}
	}
	if players[dbgen.TeamSideT] != 5 || players[dbgen.TeamSideCt] != 5 || dead != 8 || !planted {
		t.Errorf("players = %v, %d died, the carrier was at the plant: %t, want 5 on each side, 8 and true", players, dead, planted)
	}
	thrower := demo.Throws[0].PlayerID
	for _, p := range r.Players {
		if (p.ID == thrower) != (p.Name == demo.Throws[0].Player) {
			t.Errorf("player %d is %s, but the throw of %d is by %s", p.ID, p.Name, thrower, demo.Throws[0].Player)
		}
	}
}

func TestOnlyFinishedRoundsAreKept(t *testing.T) {
	whole := readDemo(t, "inferno")
	hole := bytes.Clone(whole)
	clear(hole[len(hole)-200_000 : len(hole)-190_000])
	for name, tc := range map[string]struct {
		data   []byte
		rounds int
	}{
		"cut off in the first round":    {whole[:len(whole)/4], 0},
		"cut off in the second round":   {whole[:len(whole)-100_000], 1},
		"damaged in the second round":   {hole, 1},
		"without anything but a warmup": {readDemo(t, "ancient-warmup"), 0},
	} {
		if demo, _ := Parse(context.Background(), bytes.NewReader(tc.data)); len(demo.Rounds) != tc.rounds {
			t.Errorf("%s: %d rounds, want %d", name, len(demo.Rounds), tc.rounds)
		}
	}
}

func TestAPlantOutsideOfARoundIsIgnored(t *testing.T) {
	var c collector
	c.bombPlanted(events.BombPlanted{})
	if c.recorder != nil || len(c.rounds) != 0 {
		t.Errorf("rounds = %+v, want none", c.rounds)
	}
}

func TestTheDeathThatEndsARoundCounts(t *testing.T) {
	demo, err := Parse(context.Background(), bytes.NewReader(readDemo(t, "inferno")))
	if err != nil {
		t.Fatal(err)
	}
	r := demo.Rounds[0]
	for _, p := range r.Players {
		if p.Died == r.End {
			return
		}
	}
	t.Errorf("nobody died at the end %d of a round that was won by an elimination", r.End)
}

func TestRecorder(t *testing.T) {
	r := newRecorder(3, 100)
	at := func(tick int) TrackPoint { return TrackPoint{Tick: tick, Position: Position{X: float64(tick)}} }
	for tick := 200; tick <= 212; tick++ {
		r.frame(tick, []playerState{
			{id: 1, name: "a", side: "t", alive: tick < 211, bomb: tick < 205, point: at(tick)},
			{id: 2, name: "b", side: "t", alive: true, bomb: tick >= 207, point: at(tick)},
			{id: 3, name: "coach", side: "t", point: at(tick)},
		})
	}
	got := r.end(213)

	want := Round{Number: 3, Start: 100, FreezeEnd: 200, End: 213, Players: []RoundPlayer{
		{ID: 1, Name: "a", Side: "t", Died: 211, Carried: []Span{{200, 205}}, Track: []TrackPoint{at(200), at(208), at(210)}},
		{ID: 2, Name: "b", Side: "t", Carried: []Span{{207, 213}}, Track: []TrackPoint{at(200), at(208), at(212)}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round = %+v\nwant    %+v", got, want)
	}

	// The last point is not repeated.
	short := newRecorder(1, 1)
	short.frame(2, []playerState{{id: 1, alive: true, point: at(2)}})
	if track := short.end(3).Players[0].Track; len(track) != 1 {
		t.Errorf("track = %v, want one point", track)
	}
}

func TestARoundRunsFromTheEndOfTheFreezeTime(t *testing.T) {
	r := newRecorder(1, 100)
	if r.isRunning(true) || !r.isRunning(false) {
		t.Error("a round starts when the freeze time is over")
	}
	r.frame(200, nil)
	if !r.isRunning(true) {
		t.Error("the end of the match stopped the last round")
	}
}

func TestARoundThatIsPlayedAgainReplacesTheFirstTry(t *testing.T) {
	var rounds []Round
	for i, number := range []int{1, 2, 3, 2, 3} {
		rounds = addRound(rounds, Round{Number: number, Start: i})
	}
	if want := []Round{{Number: 1, Start: 0}, {Number: 2, Start: 3}, {Number: 3, Start: 4}}; !reflect.DeepEqual(rounds, want) {
		t.Errorf("rounds = %+v, want %+v", rounds, want)
	}
}
