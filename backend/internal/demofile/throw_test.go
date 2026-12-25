package demofile

import (
	"reflect"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// moving returns the last ticks of a player who moves along x with a speed in units per
// second, ending with tick 100.
func moving(speed float64, change func(*sample)) []sample {
	var history []sample
	for tick := 90; tick <= 100; tick++ {
		s := sample{tick: tick, position: Position{X: speed / 64 * float64(tick-90)}, onGround: true, strength: 1}
		if change != nil {
			change(&s)
		}
		history = append(history, s)
	}
	return history
}

func TestTechnique(t *testing.T) {
	ducked := func(s *sample) { s.ducked = true }
	jumpThrow := func(s *sample) { s.jumpThrow = s.tick > 95 }
	inTheAir := func(s *sample) { s.onGround = s.tick < 95 }
	longAgo := append([]sample{{tick: 50, onGround: true, jumpThrow: true}}, moving(0, nil)...)

	for name, tc := range map[string]struct {
		history []sample
		want    dbgen.ThrowTechnique
	}{
		"standing":                     {moving(0, nil), dbgen.ThrowTechniqueStanding},
		"almost standing":              {moving(9, nil), dbgen.ThrowTechniqueStanding},
		"crouching":                    {moving(0, ducked), dbgen.ThrowTechniqueCrouch},
		"walking":                      {moving(120, nil), dbgen.ThrowTechniqueWalk},
		"walking crouched":             {moving(80, ducked), dbgen.ThrowTechniqueWalk},
		"running":                      {moving(245, nil), dbgen.ThrowTechniqueRun},
		"jump throw":                   {moving(0, jumpThrow), dbgen.ThrowTechniqueJump},
		"jump throw while running":     {moving(200, jumpThrow), dbgen.ThrowTechniqueRunJump},
		"in the air without the flag":  {moving(20, inTheAir), dbgen.ThrowTechniqueJump},
		"a jump throw long before":     {longAgo, dbgen.ThrowTechniqueStanding},
		"a player who just appeared":   {moving(245, nil)[10:], dbgen.ThrowTechniqueStanding},
		"too short to measure a speed": {moving(245, nil)[7:], dbgen.ThrowTechniqueStanding},
	} {
		if got := analyze(tc.history).technique; got != tc.want {
			t.Errorf("%s: technique = %s, want %s", name, got, tc.want)
		}
	}
}

func TestThePositionOfAJumpThrowIsWhereTheJumpBegan(t *testing.T) {
	jump := moving(64, func(s *sample) {
		s.jumpThrow = s.tick > 95
		if s.tick >= 95 {
			s.onGround, s.position.Z = false, float64(s.tick-90)
		}
	})
	if got, want := analyze(jump).position, (Position{X: 4}); got != want {
		t.Errorf("position = %v, want the last one on the ground %v", got, want)
	}
	if got, want := analyze(moving(64, nil)).position, (Position{X: 10}); got != want {
		t.Errorf("position of a throw on the ground = %v, want the one of the throw %v", got, want)
	}
	falling := moving(0, func(s *sample) { s.onGround, s.position.Z = false, float64(-s.tick) })
	if got, want := analyze(falling).position, (Position{Z: -100}); got != want {
		t.Errorf("position after a second in the air = %v, want the one of the throw %v", got, want)
	}
}

func TestStrength(t *testing.T) {
	for value, want := range map[float64]dbgen.ThrowStrength{
		0: dbgen.ThrowStrengthRightClick, 0.2: dbgen.ThrowStrengthRightClick, 0.5: dbgen.ThrowStrengthBothClicks,
		0.7: dbgen.ThrowStrengthBothClicks, 0.9: dbgen.ThrowStrengthLeftClick, 1: dbgen.ThrowStrengthLeftClick,
		-1: dbgen.ThrowStrengthLeftClick, // unknown: the usual throw
	} {
		// At the moment of the throw the player already holds another weapon.
		history := moving(0, func(s *sample) {
			s.strength = value
			if s.tick == 100 {
				s.strength = -1
			}
		})
		if got := analyze(history).strength; got != want {
			t.Errorf("strength %v = %s, want %s", value, got, want)
		}
	}
}

func TestRememberKeepsOneSecond(t *testing.T) {
	var history []sample
	for tick := 1; tick <= 200; tick++ {
		history = remember(history, sample{tick: tick})
	}
	if len(history) != 64 || history[0].tick != 137 || history[63].tick != 200 {
		t.Errorf("%d samples from %d to %d, want 64 from 137 to 200", len(history), history[0].tick, history[len(history)-1].tick)
	}
}

func TestNormalizeAngle(t *testing.T) {
	for degrees, want := range map[float64]float64{0: 0, 90: 90, 270: -90, 359.5: -0.5, -12.5: -12.5} {
		if got := normalizeAngle(degrees); got != want {
			t.Errorf("normalizeAngle(%v) = %v, want %v", degrees, got, want)
		}
	}
}

func TestLanded(t *testing.T) {
	newFlight := func(grenade dbgen.GrenadeType, endTick int) *flight {
		f := &flight{thrower: "alice", throw: Throw{GrenadeType: grenade}}
		if endTick > 0 {
			f.end(endTick, Position{X: 100}, []Position{{X: 1}, {X: 100}})
		}
		return f
	}
	fires := []fire{
		{"alice", 510, Position{X: 150}},
		{"alice", 495, Position{X: 110}},
		{"alice", 505, Position{X: 120}},
		{"bobby", 500, Position{X: 100}},
		{"alice", 530, Position{X: 101}},
	}
	for name, tc := range map[string]struct {
		flight *flight
		want   []float64 // the x of the targets
	}{
		"still in the air":                    {newFlight(dbgen.GrenadeTypeSmoke, 0), nil},
		"a smoke":                             {newFlight(dbgen.GrenadeTypeSmoke, 500), []float64{100}},
		"a molotov gets the nearest own fire": {newFlight(dbgen.GrenadeTypeMolotov, 500), []float64{110}},
		"a molotov that bursts in the air":    {newFlight(dbgen.GrenadeTypeMolotov, 900), []float64{100}},
	} {
		var got []float64
		for _, throw := range landed([]*flight{tc.flight}, fires) {
			got = append(got, throw.Target.X)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: targets = %v, want %v", name, got, tc.want)
		}
	}

	smoke := newFlight(dbgen.GrenadeTypeSmoke, 500)
	smoke.end(1700, Position{X: 7}, nil) // when it is gone
	if smoke.endTick != 500 || smoke.throw.Target.X != 100 || len(smoke.throw.Path) != 2 {
		t.Errorf("the second end replaced the first one: %+v", smoke)
	}
}
