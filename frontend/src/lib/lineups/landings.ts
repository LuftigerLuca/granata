import type { Lineup } from "@/lib/lineups/schema";
import type { Point } from "@/lib/radar/transform";

/** About the radius of a smoke in game units: what lands closer together covers the same spot. */
export const LANDING_RADIUS = 144;

/** Lineups with the same grenade type that land at the same spot. */
export interface Landing {
  /** The id of its first lineup. */
  id: string;
  type: Lineup["grenadeType"];
  layer: string;
  /** The middle of where the lineups land. */
  position: Point;
  lineups: Lineup[];
}

/** Groups the lineups by where they land. Each one joins the first spot that is close enough. */
export function groupLandings(lineups: readonly Lineup[]): Landing[] {
  const spots: Lineup[][] = [];
  for (const lineup of lineups) {
    const spot = spots.find(
      ([first]) =>
        first.grenadeType === lineup.grenadeType &&
        first.targetLayer === lineup.targetLayer &&
        Math.hypot(
          first.target.x - lineup.target.x,
          first.target.y - lineup.target.y,
        ) <= LANDING_RADIUS,
    );
    if (spot) {
      spot.push(lineup);
    } else {
      spots.push([lineup]);
    }
  }
  return spots.map((spot) => ({
    id: spot[0].id,
    type: spot[0].grenadeType,
    layer: spot[0].targetLayer,
    position: {
      x: spot.reduce((sum, l) => sum + l.target.x, 0) / spot.length,
      y: spot.reduce((sum, l) => sum + l.target.y, 0) / spot.length,
    },
    lineups: spot,
  }));
}
