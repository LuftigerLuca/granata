import { GrenadeShape } from "@/components/lineups/grenade-symbol";
import type { components } from "@/lib/api/schema";
import { splitByLayer, type LayerPoint } from "@/lib/radar/paths";
import { createTransform, toPixel, type Point } from "@/lib/radar/transform";
import { cn } from "@/lib/utils";

// What is drawn on a radar, in image pixels: for the map to use (RadarMap) and for the still
// picture of it (RadarPicture).

export type MapLayer = components["schemas"]["MapLayer"];
/** A layer with an image. */
export type RadarLayer = MapLayer & { radar: NonNullable<MapLayer["radar"]> };

type MarkerKind = "throw" | "target" | "guess";

const MARKER_STYLES: Record<MarkerKind, string> = {
  throw: "fill-primary stroke-background",
  target: "fill-transparent stroke-primary",
  guess: "fill-foreground stroke-background",
};

export interface MapMarker {
  id: string;
  /** Names the marker for screen readers and as a tooltip. */
  label: string;
  /**
   * A game position. The marker shows on the layer named in `layer`; without
   * one, on the layer for the altitude z; without either, on every layer.
   */
  position: { x: number; y: number; z?: number };
  layer?: string;
  /** Shows the marker faintly on the other layers, too, instead of not at all. */
  everyLayer?: boolean;
  kind?: MarkerKind;
  /** Draws the marker as the symbol of this grenade type instead of its kind. */
  grenade?: components["schemas"]["GrenadeType"];
  /** How many things the marker stands for; shown from 2 on. */
  count?: number;
  /** Highlights the marker, for maps where several can be selected. */
  selected?: boolean;
  /**
   * Draws the marker smaller and paler, for maps with so many that they would hide each
   * other. The selected markers are then drawn above all others.
   */
  muted?: boolean;
  /** Draws the marker as a shape with a short text instead of its kind. */
  badge?: MarkerBadge;
  /** A short text at the corner of the marker. */
  tag?: string;
  /** The colors of the tag, by default those of the app. */
  tagColor?: { fill: string; text: string };
  /** Makes the marker pale, because something else is highlighted. */
  faded?: boolean;
  /** Keeps the marker where it is when the others can be moved. */
  fixed?: boolean;
}

export interface MarkerBadge {
  shape: "circle" | "square" | "diamond";
  text?: string;
  /** The color, as a fill class. */
  className: string;
  small?: boolean;
}

/** A line over several places, which can lead from one layer to another. */
export interface MapPath {
  id: string;
  points: readonly LayerPoint[];
  /** The color, as a stroke class. */
  className: string;
  dashed?: boolean;
  faded?: boolean;
}

/** Where somebody looks. */
export interface MapCone {
  id: string;
  at: LayerPoint;
  /** The view angle in degrees, as in the game: 0 is east, 90 north. */
  yaw: number;
  /** The color, as a fill class. */
  className: string;
  faded?: boolean;
}

export const hasRadar = (layer: MapLayer): layer is RadarLayer =>
  layer.radar !== undefined;

/** Dark with a bright edge: many bright dots together would look like a smoke. */
export const MUTED_DOT = "fill-background stroke-foreground";

/** Half of the angle that a cone covers. */
const CONE_ANGLE = Math.PI / 6;

const pointList = (points: readonly Point[]) =>
  points.map((p) => `${p.x},${p.y}`).join(" ");

/** Where somebody looks. `size` is the size of the shown part of the image. */
export function Cones({
  cones,
  layer,
  size,
}: {
  cones: readonly MapCone[];
  layer: RadarLayer;
  size: number;
}) {
  const transform = createTransform(layer.radar);
  return cones.map((cone) => {
    const at = toPixel(transform, cone.at);
    // The y axis of the image points down.
    const middle = (-cone.yaw * Math.PI) / 180;
    const reach = size / 9;
    const [from, to] = [middle - CONE_ANGLE, middle + CONE_ANGLE].map(
      (angle) =>
        `${at.x + reach * Math.cos(angle)} ${at.y + reach * Math.sin(angle)}`,
    );
    return (
      <path
        key={cone.id}
        data-cone={cone.id}
        d={`M${at.x} ${at.y}L${from}A${reach} ${reach} 0 0 1 ${to}Z`}
        className={cn(
          cone.className,
          "stroke-black",
          cone.faded || cone.at.layer !== layer.slug
            ? "opacity-15"
            : "opacity-45",
        )}
        strokeWidth={1}
        vectorEffect="non-scaling-stroke"
      />
    );
  });
}

/** The lines over several places. Their parts on other layers are pale. */
export function Paths({
  paths,
  layer,
}: {
  paths: readonly MapPath[];
  layer: RadarLayer;
}) {
  const transform = createTransform(layer.radar);
  return paths.map((path) => (
    <g
      key={path.id}
      data-path={path.id}
      className={cn(path.faded && "opacity-25")}
    >
      {splitByLayer(path.points, layer.slug).map((run, index) => (
        <PathLine
          key={index}
          points={run.points.map((p) => toPixel(transform, p))}
          className={cn(path.className, !run.shown && "opacity-35")}
          dashed={path.dashed}
        />
      ))}
    </g>
  ));
}

/** The look of a marker. `unit` is the radius of a plain marker, which the tag goes by. */
export function MarkerShape({
  marker,
  center: pixel,
  radius,
  unit,
}: {
  marker: MapMarker;
  center: Point;
  radius: number;
  unit: number;
}) {
  const tag =
    marker.tag ??
    (marker.count !== undefined && marker.count > 1
      ? String(marker.count)
      : undefined);
  return (
    <>
      {marker.grenade ? (
        <GrenadeShape type={marker.grenade} center={pixel} radius={radius} />
      ) : marker.badge ? (
        <Badge {...marker.badge} center={pixel} radius={radius} />
      ) : (
        <circle
          cx={pixel.x}
          cy={pixel.y}
          r={radius}
          className={
            marker.muted ? MUTED_DOT : MARKER_STYLES[marker.kind ?? "throw"]
          }
          strokeWidth={2}
          vectorEffect="non-scaling-stroke"
        />
      )}
      {tag && (
        <g data-count={tag}>
          <circle
            cx={pixel.x + radius}
            cy={pixel.y - radius}
            r={unit * (tag.length > 2 ? 1.4 : 1.05)}
            className={cn(
              marker.tagColor?.fill ?? "fill-primary",
              "stroke-background",
            )}
            strokeWidth={1}
            vectorEffect="non-scaling-stroke"
          />
          <text
            x={pixel.x + radius}
            y={pixel.y - radius}
            fontSize={unit * 1.5}
            textAnchor="middle"
            dominantBaseline="central"
            className={cn(
              marker.tagColor?.text ?? "fill-primary-foreground",
              "font-medium",
            )}
          >
            {tag}
          </text>
        </g>
      )}
    </>
  );
}

/** A line with a dark edge, which separates it from light parts of a radar. */
export function PathLine({
  points,
  className,
  dashed,
}: {
  points: readonly Point[];
  className: string;
  dashed?: boolean;
}) {
  const line = {
    points: pointList(points),
    fill: "none",
    strokeLinejoin: "round",
    strokeLinecap: "round",
    vectorEffect: "non-scaling-stroke",
    strokeDasharray: dashed ? "2 7" : undefined,
  } as const;
  return (
    <g className={className}>
      <polyline {...line} className="stroke-black" strokeWidth={6} />
      <polyline {...line} strokeWidth={3} />
    </g>
  );
}

/** A shape with a short text in it. */
function Badge({
  shape,
  text,
  className,
  center: { x, y },
  radius,
}: MarkerBadge & { center: Point; radius: number }) {
  const style = {
    className: cn(className, "stroke-black"),
    strokeWidth: 1.5,
    vectorEffect: "non-scaling-stroke",
  } as const;
  const wide = radius * 1.25;
  return (
    <g data-badge={shape}>
      {shape === "circle" && <circle cx={x} cy={y} r={radius} {...style} />}
      {shape === "square" && (
        <rect
          x={x - radius}
          y={y - radius}
          width={radius * 2}
          height={radius * 2}
          {...style}
        />
      )}
      {shape === "diamond" && (
        <polygon
          points={pointList([
            { x, y: y - wide },
            { x: x + wide, y },
            { x, y: y + wide },
            { x: x - wide, y },
          ])}
          {...style}
        />
      )}
      {text && (
        <text
          x={x}
          y={y}
          fontSize={radius * 1.2}
          textAnchor="middle"
          dominantBaseline="central"
          className="fill-black font-bold"
        >
          {text}
        </text>
      )}
    </g>
  );
}
