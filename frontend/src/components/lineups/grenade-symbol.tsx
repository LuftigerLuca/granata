import type { Lineup } from "@/lib/lineups/schema";
import type { Point } from "@/lib/radar/transform";
import { cn } from "@/lib/utils";

type GrenadeType = Lineup["grenadeType"];

/** A star with the given number of spikes around the center of the drawing. */
function star(spikes: number, outer: number, inner: number) {
  const corners = Array.from({ length: spikes * 2 }, (_, i) => {
    const angle = (i * Math.PI) / spikes - Math.PI / 2;
    const radius = i % 2 === 0 ? outer : inner;
    const at = (part: number) => (12 + part * radius).toFixed(2);
    return `${at(Math.cos(angle))} ${at(Math.sin(angle))}`;
  });
  return `M${corners.join("L")}Z`;
}

// Drawn in a square of 24 with the center at 12, 12. The silhouettes differ, so nobody has
// to tell the colors apart; the black outline separates them from a light background and the
// bright fill from a dark one.
const SYMBOLS: Record<
  GrenadeType,
  { fill: string; outline: string; detail?: { fill: string; path: string } }
> = {
  // a cloud of smoke
  smoke: {
    fill: "fill-slate-200",
    outline:
      "M6 20a4.6 4.6 0 0 1-2.2-8.6A4.8 4.8 0 0 1 8 5.6a5 5 0 0 1 8.4-.4 4.6 4.6 0 0 1 4.2 6A4.6 4.6 0 0 1 18.4 20Z",
    detail: {
      fill: "fill-slate-400",
      path: "M7 17.6a2.8 2.8 0 0 1 .6-5.5 3.6 3.6 0 0 1 6.6-.6 3.2 3.2 0 0 1 2.8 6.1Z",
    },
  },
  // a bolt of lightning
  flash: {
    fill: "fill-yellow-300",
    outline: "M14.5 1 3.5 13.6H10L8.6 23 20.5 9.6H13.6Z",
  },
  // a flame
  molotov: {
    fill: "fill-orange-500",
    outline:
      "M12.6 1c.5 4.2 7.4 7 7.4 13.6A8 8 0 0 1 12 23a8 8 0 0 1-8-8.2c0-3 1.6-5.2 3.2-7 .3 1.9 1 3 2.2 3.6C9 7.5 10 3.5 12.6 1Z",
    detail: {
      fill: "fill-yellow-300",
      path: "M12.2 12.5c.4 2 3 3 3 5.7a3.2 3.2 0 0 1-6.4 0c0-2.3 2.7-3.2 3.4-5.7Z",
    },
  },
  // an explosion
  he: {
    fill: "fill-red-500",
    outline: star(9, 11.5, 6.8),
    detail: { fill: "fill-amber-200", path: star(9, 5.6, 3.2) },
  },
};

interface GrenadeShapeProps {
  type: GrenadeType;
  center: Point;
  radius: number;
}

/** A picture of what a grenade does, to be drawn inside an SVG. */
export function GrenadeShape({ type, center, radius }: GrenadeShapeProps) {
  const { fill, outline, detail } = SYMBOLS[type];
  const scale = radius / 12;
  return (
    <g
      data-grenade={type}
      transform={`translate(${center.x - radius} ${center.y - radius}) scale(${scale})`}
    >
      <path
        d={outline}
        className={cn(fill, "stroke-black")}
        strokeWidth={1.5}
        strokeLinejoin="round"
        vectorEffect="non-scaling-stroke"
      />
      {detail && <path d={detail.path} className={detail.fill} />}
    </g>
  );
}

/** The same picture as an icon next to text that names the type. */
export function GrenadeIcon({ type }: { type: GrenadeType }) {
  return (
    <svg aria-hidden viewBox="-1.1 -1.1 2.2 2.2" className="size-5 shrink-0">
      <GrenadeShape type={type} center={{ x: 0, y: 0 }} radius={1} />
    </svg>
  );
}
