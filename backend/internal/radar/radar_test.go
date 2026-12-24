package radar_test

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"testing/quick"

	"github.com/LuftigerLuca/granata/backend/internal/radar"
)

type point struct{ X, Y float64 }

type vectors struct {
	Transforms []struct {
		Name    string
		OriginX float64
		OriginY float64
		Scale   float64
		Points  []struct {
			Label string
			World point
			Pixel point
		}
	}
	Layers []struct {
		Name   string
		Ranges []struct{ Min, Max *float64 }
		Cases  []struct {
			Z     float64
			Layer int
			Why   string
		}
	}
}

func loadVectors(t *testing.T) vectors {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/radar/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestTransformMatchesTheSharedVectors(t *testing.T) {
	v := loadVectors(t)
	if len(v.Transforms) != 8 {
		t.Fatalf("vectors for %d maps, want 8", len(v.Transforms))
	}

	for _, tr := range v.Transforms {
		transform, err := radar.New(tr.OriginX, tr.OriginY, tr.Scale)
		if err != nil {
			t.Fatalf("%s: %v", tr.Name, err)
		}
		for _, p := range tr.Points {
			t.Run(tr.Name+": "+p.Label, func(t *testing.T) {
				// Forward: the same operations on the same doubles give identical results.
				px, py := transform.ToPixel(p.World.X, p.World.Y)
				if px != p.Pixel.X || py != p.Pixel.Y {
					t.Errorf("ToPixel(%v, %v) = (%v, %v), want (%v, %v)", p.World.X, p.World.Y, px, py, p.Pixel.X, p.Pixel.Y)
				}
				// Backward: a multiplication instead of a division, so allow the last bits to differ.
				x, y := transform.ToWorld(p.Pixel.X, p.Pixel.Y)
				if !closeTo(x, p.World.X) || !closeTo(y, p.World.Y) {
					t.Errorf("ToWorld(%v, %v) = (%v, %v), want (%v, %v)", p.Pixel.X, p.Pixel.Y, x, y, p.World.X, p.World.Y)
				}
			})
		}
	}
}

func closeTo(got, want float64) bool {
	return math.Abs(got-want) <= 1e-9*math.Max(1, math.Abs(want))
}

func TestTheImageCornersAreTheOverviewOrigin(t *testing.T) {
	transform, err := radar.New(-3230, 1713, 5)
	if err != nil {
		t.Fatal(err)
	}
	if px, py := transform.ToPixel(-3230, 1713); px != 0 || py != 0 {
		t.Errorf("upper left corner = (%v, %v), want (0, 0)", px, py)
	}
	if px, py := transform.ToPixel(-3230+1024*5, 1713-1024*5); px != 1024 || py != 1024 {
		t.Errorf("lower right corner = (%v, %v), want (1024, 1024)", px, py)
	}
}

func TestTheYAxisIsFlipped(t *testing.T) {
	transform, _ := radar.New(0, 0, 1)
	_, up := transform.ToPixel(0, 10)
	_, down := transform.ToPixel(0, -10)
	if !(up < down) {
		t.Errorf("a higher game y gives pixel y %v, a lower one %v; want the higher one to be smaller", up, down)
	}
	left, _ := transform.ToPixel(-10, 0)
	right, _ := transform.ToPixel(10, 0)
	if !(left < right) {
		t.Errorf("x does not grow to the right: %v, %v", left, right)
	}
}

func TestRoundTrip(t *testing.T) {
	transform, _ := radar.New(-4831, 1781, 5.2)
	roundTrip := func(a, b uint16) bool {
		// positions across the whole range of the game, in steps of a quarter unit
		x, y := float64(a)/4-8192, float64(b)/4-8192
		px, py := transform.ToPixel(x, y)
		gx, gy := transform.ToWorld(px, py)
		return closeTo(gx, x) && closeTo(gy, y)
	}
	if err := quick.Check(roundTrip, &quick.Config{MaxCount: 2000}); err != nil {
		t.Error(err)
	}

	pixelRoundTrip := func(a, b uint16) bool {
		px, py := float64(a)/16, float64(b)/16
		gx, gy := transform.ToWorld(px, py)
		bx, by := transform.ToPixel(gx, gy)
		return closeTo(bx, px) && closeTo(by, py)
	}
	if err := quick.Check(pixelRoundTrip, &quick.Config{MaxCount: 2000}); err != nil {
		t.Error(err)
	}
}

func TestNewRejectsAnInvalidScale(t *testing.T) {
	for name, scale := range map[string]float64{
		"zero": 0, "negative": -5, "NaN": math.NaN(), "infinite": math.Inf(1),
	} {
		if _, err := radar.New(0, 0, scale); err == nil {
			t.Errorf("New(scale = %s) = nil, want an error", name)
		}
	}
}

func TestSelectLayerMatchesTheSharedVectors(t *testing.T) {
	for _, l := range loadVectors(t).Layers {
		ranges := make([]radar.Range, len(l.Ranges))
		for i, r := range l.Ranges {
			ranges[i] = radar.Range{Min: r.Min, Max: r.Max}
		}
		for _, c := range l.Cases {
			t.Run(l.Name+": "+c.Why, func(t *testing.T) {
				if got := radar.SelectLayer(ranges, c.Z); got != c.Layer {
					t.Errorf("SelectLayer(z = %v) = %d, want %d", c.Z, got, c.Layer)
				}
			})
		}
	}
}

func TestSelectLayerWithoutRanges(t *testing.T) {
	if got := radar.SelectLayer(nil, 123); got != 0 {
		t.Errorf("SelectLayer(nil) = %d, want 0", got)
	}
}
