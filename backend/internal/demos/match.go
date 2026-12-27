package demos

import (
	"math"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
)

// How far a throw can be from a lineup, measured with real demos (docs/demo-import.md).
const (
	// maxThrowDistance is the horizontal distance between the throw positions in game units.
	maxThrowDistance = 50
	// maxViewAngle is the angle between the directions of view in degrees.
	maxViewAngle = 2
	// maxTargetDistance is how far from the target a grenade still counts as a hit.
	maxTargetDistance = 150
)

// Match is the lineup that a throw repeats, and how well the throw landed.
type Match struct {
	LineupID uuid.UUID
	Title    string
	// Hit says that the grenade landed at the target of the lineup.
	Hit bool
	// Distance is the horizontal distance to the target in game units.
	Distance float64
	// OtherLevel says that the grenade landed on another layer than the target.
	OtherLevel bool
}

// direction is a unit vector. Comparing vectors needs no special case where yaw jumps from
// 180 to -180, or where it means nothing because the player looks straight up.
type direction struct{ x, y, z float64 }

func directionOf(pitch, yaw float64) direction {
	sinPitch, cosPitch := math.Sincos(pitch * math.Pi / 180)
	sinYaw, cosYaw := math.Sincos(yaw * math.Pi / 180)
	return direction{cosPitch * cosYaw, cosPitch * sinYaw, sinPitch}
}

// angleTo returns the angle between two directions in degrees.
func (d direction) angleTo(o direction) float64 {
	dot := d.x*o.x + d.y*o.y + d.z*o.z
	// Rounding can take it just out of the range of the arc cosine.
	return math.Acos(max(-1, min(1, dot))) * 180 / math.Pi
}

// candidate is a lineup with its direction of view.
type candidate struct {
	dbgen.ListLineupsOnMapOfDemoRow
	view direction
}

func candidates(lineups []dbgen.ListLineupsOnMapOfDemoRow) []candidate {
	result := make([]candidate, len(lineups))
	for i, l := range lineups {
		result[i] = candidate{l, directionOf(l.Pitch, l.Yaw)}
	}
	return result
}

// findMatch returns the lineup that is most similar to a throw, or nil if none is similar
// enough. The altitude is not compared, because a lineup does not need to have one; the layer
// says which level it is on. Technique and strength only decide between several lineups,
// because the demo does not always tell them reliably. Where the grenade landed does not
// decide, or a failed throw would be taken for another lineup.
func findMatch(t demofile.Throw, throwLayer, targetLayer string, lineups []candidate) *Match {
	view := directionOf(t.Pitch, t.Yaw)
	var best *candidate
	var bestDifferences int
	var bestDeviation float64
	for i := range lineups {
		l := &lineups[i]
		if l.GrenadeType != t.GrenadeType || l.Side != t.Side || l.ThrowLayerSlug != throwLayer {
			continue
		}
		distance := math.Hypot(l.ThrowX-t.Position.X, l.ThrowY-t.Position.Y)
		if distance > maxThrowDistance {
			continue
		}
		angle := view.angleTo(l.view)
		if angle > maxViewAngle {
			continue
		}
		differences := 0
		if l.Technique != t.Technique {
			differences++
		}
		if l.Strength != t.Strength {
			differences++
		}
		// Both parts are between 0 and 1.
		deviation := distance/maxThrowDistance + angle/maxViewAngle
		if best == nil || differences < bestDifferences || differences == bestDifferences && deviation < bestDeviation {
			best, bestDifferences, bestDeviation = l, differences, deviation
		}
	}
	if best == nil {
		return nil
	}
	missedBy := math.Hypot(best.TargetX-t.Target.X, best.TargetY-t.Target.Y)
	otherLevel := best.TargetLayerSlug != targetLayer
	return &Match{
		LineupID: best.ID, Title: best.Title,
		Hit: !otherLevel && missedBy <= maxTargetDistance, Distance: missedBy, OtherLevel: otherLevel,
	}
}
