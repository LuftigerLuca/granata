import type { Lineup } from "@/lib/lineups/schema";
import type { Point } from "@/lib/radar/transform";
import { cn } from "@/lib/utils";

type GrenadeType = Lineup["grenadeType"];

// Every type has its own shape as well, so nobody has to tell the colors apart.
// The corners are relative to the center, for a radius of 1.
const SYMBOLS: Record<GrenadeType, { fill: string; corners?: number[][] }> = {
  smoke: { fill: "fill-sky-400" },
  flash: {
    fill: "fill-yellow-300",
    corners: [
      [0, -1.3],
      [1.3, 0],
      [0, 1.3],
      [-1.3, 0],
    ],
  },
  molotov: {
    fill: "fill-orange-500",
    corners: [
      [0, -1.3],
      [1.2, 0.9],
      [-1.2, 0.9],
    ],
  },
  he: {
    fill: "fill-emerald-500",
    corners: [
      [-0.95, -0.95],
      [0.95, -0.95],
      [0.95, 0.95],
      [-0.95, 0.95],
    ],
  },
};

interface GrenadeShapeProps {
  type: GrenadeType;
  center: Point;
  radius: number;
}

/** The shape of a grenade type, to be drawn inside an SVG. */
export function GrenadeShape({ type, center, radius }: GrenadeShapeProps) {
  const { fill, corners } = SYMBOLS[type];
  const shared = {
    "data-grenade": type,
    className: cn(fill, "stroke-black"),
    strokeWidth: 1.5,
    vectorEffect: "non-scaling-stroke",
  } as const;
  if (!corners) {
    return <circle cx={center.x} cy={center.y} r={radius} {...shared} />;
  }
  const points = corners
    .map(([x, y]) => `${center.x + x * radius},${center.y + y * radius}`)
    .join(" ");
  return <polygon points={points} strokeLinejoin="round" {...shared} />;
}

/** The same shape as an icon next to text that names the type. */
export function GrenadeIcon({ type }: { type: GrenadeType }) {
  return (
    <svg aria-hidden viewBox="-1.6 -1.6 3.2 3.2" className="size-4 shrink-0">
      <GrenadeShape type={type} center={{ x: 0, y: 0 }} radius={1} />
    </svg>
  );
}
