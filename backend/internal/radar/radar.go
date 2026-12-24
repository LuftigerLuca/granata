// Package radar converts between game coordinates and the pixels of a radar
// image, and picks the radar layer for an altitude. The functions are pure; the
// TypeScript module frontend/src/lib/radar/transform.ts does the same, and both
// are tested against the vectors in testdata/radar/vectors.json.
package radar

import (
	"errors"
	"math"
)

// Transform converts between game coordinates and radar image pixels. The origin
// is the game coordinate of the upper left corner of the image and Scale the game
// units per pixel, as in the overview files of the game.
type Transform struct {
	OriginX float64
	OriginY float64
	Scale   float64
}

// New returns a Transform. The scale must be a positive, finite number.
func New(originX, originY, scale float64) (Transform, error) {
	if !(scale > 0) || math.IsInf(scale, 0) {
		return Transform{}, errors.New("radar scale must be a positive, finite number")
	}
	return Transform{OriginX: originX, OriginY: originY, Scale: scale}, nil
}

// ToPixel returns the pixel of the game position (x, y). The y axis of the game
// points up, the one of the image points down.
func (t Transform) ToPixel(x, y float64) (px, py float64) {
	return (x - t.OriginX) / t.Scale, (t.OriginY - y) / t.Scale
}

// ToWorld returns the game position of the pixel (px, py).
func (t Transform) ToWorld(px, py float64) (x, y float64) {
	return t.OriginX + px*t.Scale, t.OriginY - py*t.Scale
}

// Range is the altitude (z) a layer covers. A nil bound is open.
type Range struct {
	Min *float64
	Max *float64
}

func (r Range) contains(z float64) bool {
	return (r.Min == nil || z >= *r.Min) && (r.Max == nil || z < *r.Max)
}

// SelectLayer returns the index of the layer for the altitude z: the first range
// with Min <= z < Max. If no range contains z (a gap, or no ranges are known), it
// returns 0, the first layer. The lower bound is inclusive and the upper bound
// exclusive, so a boundary altitude belongs to exactly one layer.
func SelectLayer(ranges []Range, z float64) int {
	for i, r := range ranges {
		if r.contains(z) {
			return i
		}
	}
	return 0
}
