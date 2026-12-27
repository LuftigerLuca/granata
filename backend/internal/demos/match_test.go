package demos

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
)

type lineup = dbgen.ListLineupsOnMapOfDemoRow

// thrown is a throw at the origin that looks along the x axis and lands 1000 units away.
var thrown = demofile.Throw{
	GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT,
	Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
	Target: demofile.Position{X: 1000},
}

// same is the lineup of that throw with some changes.
func same(title string, changes ...func(*lineup)) lineup {
	l := lineup{
		ID: uuid.New(), Title: title, GrenadeType: thrown.GrenadeType, Side: thrown.Side,
		Technique: thrown.Technique, Strength: thrown.Strength,
		ThrowLayerSlug: "default", TargetLayerSlug: "default", TargetX: 1000,
	}
	for _, change := range changes {
		change(&l)
	}
	return l
}

func find(t demofile.Throw, lineups ...lineup) *Match {
	return findMatch(t, "default", "default", candidates(lineups))
}

func TestALineupHasToBeSimilar(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*lineup)
		want   bool
	}{
		"the same":                 {func(*lineup) {}, true},
		"another grenade":          {func(l *lineup) { l.GrenadeType = dbgen.GrenadeTypeFlash }, false},
		"the other side":           {func(l *lineup) { l.Side = dbgen.TeamSideCt }, false},
		"another level":            {func(l *lineup) { l.ThrowLayerSlug = "lower" }, false},
		"49 units away":            {func(l *lineup) { l.ThrowX, l.ThrowY = 29.4, 39.2 }, true},
		"51 units away":            {func(l *lineup) { l.ThrowX, l.ThrowY = 30.6, 40.8 }, false},
		"1.9 degrees to the side":  {func(l *lineup) { l.Yaw = 1.9 }, true},
		"2.1 degrees to the side":  {func(l *lineup) { l.Yaw = -2.1 }, false},
		"1.9 degrees up":           {func(l *lineup) { l.Pitch = -1.9 }, true},
		"2.1 degrees up":           {func(l *lineup) { l.Pitch = -2.1 }, false},
		"another technique":        {func(l *lineup) { l.Technique = dbgen.ThrowTechniqueRun }, true},
		"another strength":         {func(l *lineup) { l.Strength = dbgen.ThrowStrengthRightClick }, true},
		"another target, far away": {func(l *lineup) { l.TargetX = -5000 }, true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := find(thrown, same("a", test.change)); (got != nil) != test.want {
				t.Errorf("match = %+v, want one: %v", got, test.want)
			}
		})
	}
	if got := find(thrown); got != nil {
		t.Errorf("match without lineups = %+v", got)
	}
}

func TestTheAngleIsRightAtTheEdges(t *testing.T) {
	for _, test := range []struct{ pitch, yaw, otherPitch, otherYaw, want float64 }{
		{0, 179.5, 0, -179.5, 1},
		{0, 180, 0, -180, 0},
		{0, -10, 0, 350, 0},
		{0, 0, 0, 180, 180},
		{-90, 0, -90, 120, 0}, // straight up, where yaw means nothing
		{-89, 0, -89, 180, 2},
	} {
		got := directionOf(test.pitch, test.yaw).angleTo(directionOf(test.otherPitch, test.otherYaw))
		if math.Abs(got-test.want) > 1e-5 {
			t.Errorf("angle between %v/%v and %v/%v = %v, want %v", test.pitch, test.yaw, test.otherPitch, test.otherYaw, got, test.want)
		}
	}

	// Rounding must not make a pair of opposite directions NaN, which no comparison excludes.
	for pitch := -90.0; pitch <= 90; pitch++ {
		for yaw := -180.0; yaw <= 0; yaw++ {
			if got := directionOf(pitch, yaw).angleTo(directionOf(-pitch, yaw+180)); !(math.Abs(got-180) <= 1e-5) {
				t.Fatalf("angle between %v/%v and its opposite = %v, want 180", pitch, yaw, got)
			}
		}
	}

	atTheEdge := thrown
	atTheEdge.Yaw = 179.5
	if got := find(atTheEdge, same("a", func(l *lineup) { l.Yaw = -179.5 })); got == nil {
		t.Error("yaw 179.5 does not match -179.5")
	}
}

func TestTheMostSimilarLineupCounts(t *testing.T) {
	near := func(l *lineup) { l.ThrowX = 5 }
	far := func(l *lineup) { l.ThrowX = 40 }
	turned := func(l *lineup) { l.Yaw = 1 }
	walk := func(l *lineup) { l.Technique = dbgen.ThrowTechniqueWalk }
	short := func(l *lineup) { l.Strength = dbgen.ThrowStrengthRightClick }
	elsewhere := func(l *lineup) { l.TargetX = 3000 }

	for name, lineups := range map[string][]lineup{
		"the nearest":                       {same("far", far), same("want", near), same("farther", far, turned)},
		"the best angle":                    {same("turned", turned), same("want")},
		"the same technique before nearer":  {same("walk", walk), same("want", far)},
		"the same strength before nearer":   {same("short", short), same("want", far)},
		"one difference is better than two": {same("both", walk, short), same("want", walk, far)},
		"the first of two that are equal":   {same("want"), same("copy")},
		"not the one whose target was hit":  {same("other", far), same("want", near, elsewhere)},
	} {
		t.Run(name, func(t *testing.T) {
			if got := find(thrown, lineups...); got == nil || got.Title != "want" {
				t.Errorf("match = %+v", got)
			}
		})
	}
}

func TestAHitIsNearTheTargetOnTheSameLevel(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*lineup)
		want   Match
	}{
		"on target":        {func(*lineup) {}, Match{Hit: true}},
		"150 units away":   {func(l *lineup) { l.TargetX, l.TargetY = 1090, 120 }, Match{Hit: true, Distance: 150}},
		"200 units away":   {func(l *lineup) { l.TargetX, l.TargetY = 1120, 160 }, Match{Distance: 200}},
		"on another level": {func(l *lineup) { l.TargetLayerSlug = "lower" }, Match{OtherLevel: true}},
	} {
		t.Run(name, func(t *testing.T) {
			l := same("a", test.change)
			test.want.LineupID, test.want.Title = l.ID, l.Title
			if got := find(thrown, l); got == nil || *got != test.want {
				t.Errorf("match = %+v, want %+v", got, test.want)
			}
		})
	}
}
