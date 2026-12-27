import type { Point } from "./transform";

export interface LayerPoint extends Point {
  /** The slug of a layer of the map. */
  layer: string;
}

/** A part of a path that is either on the shown layer or not. */
export interface PathRun {
  shown: boolean;
  points: LayerPoint[];
}

/**
 * Splits a path into the parts on a layer and the parts on others. A step between two
 * layers, like stairs, counts as shown on both.
 */
export function splitByLayer(
  points: readonly LayerPoint[],
  layer: string,
): PathRun[] {
  const runs: PathRun[] = [];
  points.slice(1).forEach((to, i) => {
    const from = points[i];
    const shown = from.layer === layer || to.layer === layer;
    const last = runs.at(-1);
    if (last?.shown === shown) {
      last.points.push(to);
    } else {
      runs.push({ shown, points: [from, to] });
    }
  });
  return runs;
}

export function distanceToLine(p: Point, a: Point, b: Point) {
  const length = Math.hypot(b.x - a.x, b.y - a.y);
  if (length === 0) {
    return Math.hypot(p.x - a.x, p.y - a.y);
  }
  const along =
    ((p.x - a.x) * (b.x - a.x) + (p.y - a.y) * (b.y - a.y)) / length;
  const t = Math.min(length, Math.max(0, along)) / length;
  return Math.hypot(p.x - a.x - t * (b.x - a.x), p.y - a.y - t * (b.y - a.y));
}

/** Leaves out the points that are closer than the tolerance to the rest (Douglas-Peucker). */
function simplify(points: readonly Point[], tolerance: number): Point[] {
  const first = points[0];
  const last = points[points.length - 1];
  let farthest = 0;
  let distance = tolerance;
  for (let i = 1; i < points.length - 1; i++) {
    const d = distanceToLine(points[i], first, last);
    if (d > distance) {
      farthest = i;
      distance = d;
    }
  }
  if (farthest === 0) {
    return [first, last];
  }
  return [
    ...simplify(points.slice(0, farthest + 1), tolerance).slice(0, -1),
    ...simplify(points.slice(farthest), tolerance),
  ];
}

/** A drawn line of at least two points with only the points that matter, at most `max` of them. */
export function simplifyStroke(
  points: readonly Point[],
  tolerance: number,
  max: number,
): Point[] {
  let result = simplify(points, tolerance);
  for (let coarser = tolerance * 2; result.length > max; coarser *= 2) {
    result = simplify(points, coarser);
  }
  return result;
}
