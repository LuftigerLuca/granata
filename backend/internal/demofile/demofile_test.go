package demofile

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"math"
	"os"
	"testing"

	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// readDemo unpacks a demo of testdata/demos.
func readDemo(t *testing.T, name string) []byte {
	t.Helper()
	file, err := os.DirFS("../../../testdata/demos").Open(name + ".dem.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	unpacked, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(unpacked)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func near(a, b, tolerance float64) bool { return math.Abs(a-b) <= tolerance }

func TestParse(t *testing.T) {
	demo, err := Parse(context.Background(), bytes.NewReader(readDemo(t, "inferno")))
	if err != nil || demo.Map != "de_inferno" || len(demo.Throws) != 3 {
		t.Fatalf("Parse() = %s with %d throws, %v, want de_inferno with 3", demo.Map, len(demo.Throws), err)
	}

	left := dbgen.ThrowStrengthLeftClick
	for i, want := range []Throw{
		{Round: 1, Tick: 4677, GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueWalk, Strength: left,
			Position: Position{618, 1954, 136}, Target: Position{975, 2686, 134}, Pitch: -3.3, Yaw: 70.1},
		{Round: 2, Tick: 12430, GrenadeType: dbgen.GrenadeTypeHe, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueRun, Strength: left,
			Position: Position{-126, 813, 55}, Target: Position{1309, 431, 149}, Pitch: -15.8, Yaw: -15.3},
		{Round: 2, Tick: 12556, GrenadeType: dbgen.GrenadeTypeMolotov, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueRun, Strength: left,
			Position: Position{195, -59, 54}, Target: Position{1241, -174, 262}, Pitch: -21.8, Yaw: 4.6},
	} {
		got := demo.Throws[i]
		if got.Round != want.Round || got.Tick != want.Tick || got.GrenadeType != want.GrenadeType || got.Side != want.Side ||
			got.Technique != want.Technique || got.Strength != want.Strength || got.Player == "" ||
			got.Position.distance(want.Position) > 1 || got.Target.distance(want.Target) > 1 ||
			!near(got.Pitch, want.Pitch, 0.1) || !near(got.Yaw, want.Yaw, 0.1) {
			t.Errorf("throw %d = %+v, want %+v", i, got, want)
		}

		// The flight starts at the hand of the player and ends at the target.
		start, end := got.Path[0], got.Path[len(got.Path)-1]
		if start.distance(got.Position) > 100 || end.distance(got.Target) > 20 || start == got.Path[1] {
			t.Errorf("throw %d: path = %v, want it from %v to %v", i, got.Path, got.Position, got.Target)
		}
	}
}

func TestThrowsOfTheWarmupAreLeftOut(t *testing.T) {
	demo, err := Parse(context.Background(), bytes.NewReader(readDemo(t, "ancient-warmup")))
	if err != nil || demo.Map != "de_ancient" || len(demo.Throws) != 0 {
		t.Errorf("Parse() = %+v, %v, want de_ancient without throws", demo, err)
	}
}

func TestOtherProjectilesAreLeftOut(t *testing.T) {
	player := &common.Player{Team: common.TeamTerrorists}
	for name, projectile := range map[string]*common.GrenadeProjectile{
		"a decoy":              {Thrower: player, WeaponInstance: &common.Equipment{Type: common.EqDecoy}},
		"without a player":     {WeaponInstance: &common.Equipment{Type: common.EqSmoke}},
		"without a grenade":    {Thrower: player},
		"thrown by spectators": {Thrower: &common.Player{Team: common.TeamSpectators}, WeaponInstance: &common.Equipment{Type: common.EqSmoke}},
	} {
		var c collector
		c.thrown(events.GrenadeProjectileThrow{Projectile: projectile})
		if len(c.flights) != 0 {
			t.Errorf("%s was recorded", name)
		}
	}
}

func TestBrokenDemos(t *testing.T) {
	whole := readDemo(t, "inferno")
	hole := bytes.Clone(whole)
	clear(hole[len(hole)-200_000 : len(hole)-190_000])

	for name, tc := range map[string]struct {
		data   []byte
		want   error
		throws int
	}{
		"empty":                 {nil, ErrIncomplete, 0},
		"only the start":        {whole[:1000], ErrIncomplete, 0},
		"cut off":               {whole[:len(whole)-100_000], ErrIncomplete, 3},
		"damaged in the middle": {hole, ErrDamaged, 3},
		"another file":          {bytes.Repeat([]byte("x"), 1000), ErrDamaged, 0},
	} {
		demo, err := Parse(context.Background(), bytes.NewReader(tc.data))
		if !errors.Is(err, tc.want) || len(demo.Throws) != tc.throws {
			t.Errorf("%s: Parse() = %d throws, %v, want %d, %v", name, len(demo.Throws), err, tc.throws, tc.want)
		}
	}
}

func TestParseCanBeStopped(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := Parse(ctx, bytes.NewReader(readDemo(t, "inferno"))); !errors.Is(err, context.Canceled) {
		t.Errorf("Parse() = %v, want %v", err, context.Canceled)
	}
}
