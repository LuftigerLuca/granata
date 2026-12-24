// Converts between game coordinates and the pixels of a radar image, and picks
// the radar layer for an altitude. The Go package backend/internal/radar does
// the same; both are tested against testdata/radar/vectors.json.

export interface Point {
  x: number;
  y: number;
}

/**
 * The radar of a layer as the API delivers it: the game coordinate of the upper
 * left corner of the image and the game units per pixel.
 */
export interface Transform {
  originX: number;
  originY: number;
  scale: number;
}

/** The altitude (z) a layer covers, as in the API. A missing bound is open. */
export interface AltitudeRange {
  altitudeMin?: number | null;
  altitudeMax?: number | null;
}

/** Returns a Transform. The scale must be a positive, finite number. */
export function createTransform({
  originX,
  originY,
  scale,
}: Transform): Transform {
  if (!(scale > 0) || !Number.isFinite(scale)) {
    throw new RangeError("The radar scale must be a positive, finite number.");
  }
  return { originX, originY, scale };
}

/** The pixel of a game position. The y axis of the game points up, the one of the image down. */
export function toPixel(t: Transform, p: Point): Point {
  return { x: (p.x - t.originX) / t.scale, y: (t.originY - p.y) / t.scale };
}

/** The game position of a pixel. */
export function toWorld(t: Transform, p: Point): Point {
  return { x: t.originX + p.x * t.scale, y: t.originY - p.y * t.scale };
}

/**
 * The index of the layer for the altitude z: the first layer with
 * altitudeMin <= z < altitudeMax. If none contains z (a gap, or no ranges are
 * known) it is 0, the first layer. The lower bound is inclusive and the upper
 * bound exclusive, so a boundary altitude belongs to exactly one layer.
 */
export function selectLayer(
  layers: readonly AltitudeRange[],
  z: number,
): number {
  const index = layers.findIndex(
    ({ altitudeMin, altitudeMax }) =>
      (altitudeMin == null || z >= altitudeMin) &&
      (altitudeMax == null || z < altitudeMax),
  );
  return Math.max(index, 0);
}
