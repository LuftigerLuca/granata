"use client";

import { Minus, Plus, RotateCcw } from "lucide-react";
import {
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
} from "react";
import type { KeyboardEvent, MouseEvent, PointerEvent } from "react";
import { GrenadeShape } from "@/components/lineups/grenade-symbol";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { components } from "@/lib/api/schema";
import {
  simplifyStroke,
  splitByLayer,
  type LayerPoint,
} from "@/lib/radar/paths";
import {
  createTransform,
  selectLayer,
  toPixel,
  toWorld,
  type Point,
} from "@/lib/radar/transform";
import {
  clampToImage,
  clampToView,
  clientToPixel,
  FULL_VIEW,
  IMAGE_SIZE,
  MIN_VIEW_SIZE,
  panBy,
  reveal,
  screenToImageDelta,
  zoomAt,
  type View,
} from "@/lib/radar/view";
import { cn } from "@/lib/utils";

export type MapLayer = components["schemas"]["MapLayer"];
type RadarLayer = MapLayer & { radar: NonNullable<MapLayer["radar"]> };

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

export interface MapLine {
  id: string;
  from: Point;
  to: Point;
}

/** A clicked game position and the slug of the layer that was shown. */
export interface MapPosition {
  x: number;
  y: number;
  layer: string;
}

interface RadarMapProps {
  layers: readonly MapLayer[];
  /** The slug of the layer to start with, by default the first one. */
  initialLayer?: string;
  markers?: readonly MapMarker[];
  lines?: readonly MapLine[];
  paths?: readonly MapPath[];
  cones?: readonly MapCone[];
  selectedMarkerId?: string;
  onMapClick?: (position: MapPosition) => void;
  onMarkerClick?: (marker: MapMarker) => void;
  /** Makes the markers draggable. Called with every movement of a dragged marker. */
  onMarkerMove?: (marker: MapMarker, position: MapPosition) => void;
  /** Called when a dragged marker is let go. */
  onMarkerDrop?: () => void;
  /**
   * The next click is meant to pick a place: the markers do not catch it, and the arrow keys
   * move a crosshair, whose place Enter picks. Names what the place is for; the focus moves
   * to the map when that changes.
   */
  placing?: string;
  /** Makes dragging draw a line instead of moving the map. Two fingers still move it. */
  drawing?: {
    /** The color of the line, as a stroke class. */
    className: string;
    maxPoints: number;
    /** Called with the simplified line when it is finished. */
    onDraw: (points: MapPosition[]) => void;
  };
  /** The accessible name of the map. */
  label?: string;
}

/** Dark with a bright edge: many bright dots together would look like a smoke. */
const MUTED_DOT = "fill-background stroke-foreground";

/** The dot of a muted throw position as an icon, for the legend of a map. */
export function ThrowPositionIcon() {
  return (
    <svg aria-hidden viewBox="0 0 20 20" className="size-5 shrink-0">
      <circle cx={10} cy={10} r={5} strokeWidth={2} className={MUTED_DOT} />
    </svg>
  );
}

const BUTTON_ZOOM = 1.5;
const WHEEL_ZOOM = 1.15;
/** A pointer that moves less than this many screen pixels is still a click. */
const DRAG_THRESHOLD = 4;
const KEY_PAN = 0.1;
/** How far an arrow key moves the crosshair, as a part of the view. */
const KEY_STEP = 0.02;
/** Half of the angle that a cone covers. */
const CONE_ANGLE = Math.PI / 6;

const center = (v: View): Point => ({
  x: v.x + v.size / 2,
  y: v.y + v.size / 2,
});
const distance = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y);

const KEY_ACTIONS: Record<string, (v: View) => View> = {
  "+": (v) => zoomAt(v, BUTTON_ZOOM, center(v)),
  "=": (v) => zoomAt(v, BUTTON_ZOOM, center(v)),
  "-": (v) => zoomAt(v, 1 / BUTTON_ZOOM, center(v)),
  "0": () => FULL_VIEW,
  ArrowLeft: (v) => panBy(v, -v.size * KEY_PAN, 0),
  ArrowRight: (v) => panBy(v, v.size * KEY_PAN, 0),
  ArrowUp: (v) => panBy(v, 0, -v.size * KEY_PAN),
  ArrowDown: (v) => panBy(v, 0, v.size * KEY_PAN),
};

const ARROWS: Record<string, Point> = {
  ArrowLeft: { x: -1, y: 0 },
  ArrowRight: { x: 1, y: 0 },
  ArrowUp: { x: 0, y: -1 },
  ArrowDown: { x: 0, y: 1 },
};

const pointList = (points: readonly Point[]) =>
  points.map((p) => `${p.x},${p.y}`).join(" ");

/**
 * A radar map with zoom (mouse wheel, pinch, buttons, keyboard), pan (drag,
 * arrow keys), markers, lines and a switch for the layers of maps with more than
 * one level. Positions are game coordinates; the component converts them with the
 * transformation of the layer. It is plain SVG, no map library.
 */
export function RadarMap({
  layers,
  initialLayer,
  markers = [],
  lines = [],
  paths = [],
  cones = [],
  selectedMarkerId,
  onMapClick,
  onMarkerClick,
  onMarkerMove,
  onMarkerDrop,
  placing,
  drawing,
  label = "Radar map",
}: RadarMapProps) {
  const radarLayers = useMemo(
    () => layers.filter((l): l is RadarLayer => l.radar !== undefined),
    [layers],
  );
  const [slug, setSlug] = useState(initialLayer ?? radarLayers[0]?.slug);
  const [view, setView] = useState<View>(FULL_VIEW);

  // In image pixels. The crosshair starts in the middle of the view.
  const [crosshair, setCrosshair] = useState<Point>();
  const [stroke, setStroke] = useState<readonly Point[]>([]);

  const mapId = useId();
  const map = useRef<SVGSVGElement>(null);
  useEffect(() => {
    if (placing) {
      map.current?.focus({ preventScroll: true });
    }
  }, [placing]);

  const pointers = useRef(new Map<number, Point>());
  const gesture = useRef({
    start: { x: 0, y: 0 },
    dragging: false,
    suppressClick: false,
    /** The dragged marker and the way from the pointer to its center, in image pixels. */
    grabbed: null as { marker: MapMarker; grip: Point } | null,
    /** The line that is being drawn, in image pixels. */
    stroke: null as Point[] | null,
  });

  // Not passive, so that zooming with the wheel does not scroll the page as well.
  const attachWheel = useCallback(
    (svg: SVGSVGElement) => {
      map.current = svg;
      const onWheel = (event: WheelEvent) => {
        event.preventDefault();
        const factor = event.deltaY < 0 ? WHEEL_ZOOM : 1 / WHEEL_ZOOM;
        const frame = svg.getBoundingClientRect();
        setView((v) =>
          zoomAt(
            v,
            factor,
            clientToPixel(v, frame, event.clientX, event.clientY),
          ),
        );
      };
      svg.addEventListener("wheel", onWheel, { passive: false });
      return () => svg.removeEventListener("wheel", onWheel);
    },
    [setView],
  );

  if (radarLayers.length === 0) {
    return (
      <p role="status" className="text-sm text-muted-foreground">
        No radar image is available for this map yet.
      </p>
    );
  }

  const layer = radarLayers.find((l) => l.slug === slug) ?? radarLayers[0];
  const transform = createTransform(layer.radar);
  const isOnLayer = ({ position, layer: markerLayer }: MapMarker) => {
    if (markerLayer !== undefined) {
      return markerLayer === layer.slug;
    }
    return (
      position.z === undefined ||
      radarLayers[selectLayer(radarLayers, position.z)].slug === layer.slug
    );
  };
  const shown = markers.filter((m) => m.everyLayer || isOnLayer(m));
  const markerRadius = view.size / 64;
  const markerId = (m: MapMarker) =>
    `${mapId}-${encodeURIComponent(m.id).replaceAll("%", "_")}`;
  const isSelected = (m: MapMarker) => m.selected ?? m.id === selectedMarkerId;
  const raised = shown.some((m) => m.muted)
    ? shown.filter((m) => isSelected(m) && isOnLayer(m))
    : [];

  /** The marker under the pointer if markers can be moved. */
  function grabMarker(event: PointerEvent<SVGSVGElement>) {
    const id = (event.target as Element)
      .closest("[data-marker]")
      ?.getAttribute("data-marker");
    const marker = shown.find((m) => m.id === id);
    if (!marker || marker.fixed || !onMarkerMove || placing) {
      return null;
    }
    const frame = event.currentTarget.getBoundingClientRect();
    const pointer = clientToPixel(view, frame, event.clientX, event.clientY);
    const at = toPixel(transform, marker.position);
    return {
      marker,
      grip: { x: at.x - pointer.x, y: at.y - pointer.y },
    };
  }

  function onPointerDown(event: PointerEvent<SVGSVGElement>) {
    gesture.current.suppressClick = false;
    pointers.current.set(event.pointerId, {
      x: event.clientX,
      y: event.clientY,
    });
    if (pointers.current.size === 1) {
      gesture.current.start = { x: event.clientX, y: event.clientY };
      gesture.current.dragging = false;
      gesture.current.grabbed = grabMarker(event);
    } else {
      // a second finger starts a pinch
      gesture.current.dragging = true;
      gesture.current.grabbed = null;
      gesture.current.stroke = null;
      setStroke([]);
    }
  }

  function onPointerMove(event: PointerEvent<SVGSVGElement>) {
    const previous = pointers.current.get(event.pointerId);
    if (!previous) {
      return;
    }
    const current = { x: event.clientX, y: event.clientY };
    const other = [...pointers.current].find(
      ([id]) => id !== event.pointerId,
    )?.[1];
    const frame = event.currentTarget.getBoundingClientRect();
    pointers.current.set(event.pointerId, current);

    if (other) {
      const factor =
        distance(current, other) / Math.max(distance(previous, other), 1);
      const middle = {
        x: (current.x + other.x) / 2,
        y: (current.y + other.y) / 2,
      };
      setView((v) =>
        zoomAt(v, factor, clientToPixel(v, frame, middle.x, middle.y)),
      );
      return;
    }
    if (!gesture.current.dragging) {
      if (distance(current, gesture.current.start) < DRAG_THRESHOLD) {
        return;
      }
      gesture.current.dragging = true;
      // Only a real drag captures the pointer, so a plain click still reaches its target.
      event.currentTarget.setPointerCapture(event.pointerId);
      if (drawing) {
        const { start } = gesture.current;
        gesture.current.stroke = [
          clampToImage(clientToPixel(view, frame, start.x, start.y)),
        ];
      }
    }
    if (gesture.current.stroke) {
      gesture.current.stroke.push(
        clampToImage(clientToPixel(view, frame, current.x, current.y)),
      );
      setStroke([...gesture.current.stroke]);
      return;
    }
    const { grabbed } = gesture.current;
    if (grabbed) {
      const pointer = clientToPixel(view, frame, current.x, current.y);
      const pixel = clampToImage({
        x: pointer.x + grabbed.grip.x,
        y: pointer.y + grabbed.grip.y,
      });
      onMarkerMove?.(grabbed.marker, {
        ...toWorld(transform, pixel),
        layer: layer.slug,
      });
      return;
    }
    setView((v) => {
      const delta = screenToImageDelta(
        v,
        frame,
        current.x - previous.x,
        current.y - previous.y,
      );
      return panBy(v, -delta.x, -delta.y);
    });
  }

  function onPointerEnd(event: PointerEvent<SVGSVGElement>) {
    pointers.current.delete(event.pointerId);
    if (gesture.current.dragging) {
      // the click that follows the end of a drag is not a click on the map
      gesture.current.suppressClick = true;
      if (gesture.current.grabbed) {
        onMarkerDrop?.();
      }
    }
    const drawn = gesture.current.stroke;
    if (drawn) {
      gesture.current.stroke = null;
      setStroke([]);
      // A canceled pointer, e.g. by a gesture of the system, did not mean to draw this.
      if (event.type === "pointerup") {
        drawing?.onDraw(
          simplifyStroke(drawn, view.size / 400, drawing.maxPoints).map(
            (pixel) => ({ ...toWorld(transform, pixel), layer: layer.slug }),
          ),
        );
      }
    }
    if (pointers.current.size === 0) {
      gesture.current.dragging = false;
    }
  }

  function onClick(event: MouseEvent<SVGSVGElement>) {
    if (gesture.current.suppressClick) {
      gesture.current.suppressClick = false;
      return;
    }
    const frame = event.currentTarget.getBoundingClientRect();
    const pixel = clientToPixel(view, frame, event.clientX, event.clientY);
    onMapClick?.({ ...toWorld(transform, pixel), layer: layer.slug });
  }

  const aim = clampToView(view, crosshair ?? center(view));

  function onKeyDown(event: KeyboardEvent<SVGSVGElement>) {
    if (placing && event.key === "Enter") {
      event.preventDefault();
      onMapClick?.({ ...toWorld(transform, aim), layer: layer.slug });
      return;
    }
    const arrow = ARROWS[event.key];
    if (placing && arrow) {
      event.preventDefault();
      const next = clampToImage({
        x: aim.x + arrow.x * view.size * KEY_STEP,
        y: aim.y + arrow.y * view.size * KEY_STEP,
      });
      setCrosshair(next);
      setView(reveal(view, next));
      return;
    }
    const action = KEY_ACTIONS[event.key];
    if (!action) {
      return;
    }
    event.preventDefault();
    setView(action);
  }

  return (
    <div className="flex w-full max-w-3xl flex-col gap-2">
      {radarLayers.length > 1 && (
        <Tabs
          value={layer.slug}
          onValueChange={(value) => setSlug(String(value))}
        >
          <TabsList aria-label="Level">
            {radarLayers.map((l) => (
              <TabsTrigger key={l.slug} value={l.slug}>
                {l.name}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
      )}
      <div className="relative aspect-square w-full overflow-hidden rounded-lg border bg-radar">
        <svg
          ref={attachWheel}
          role="application"
          aria-label={label}
          tabIndex={0}
          viewBox={`${view.x} ${view.y} ${view.size} ${view.size}`}
          className={cn(
            "group/map size-full touch-none select-none outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
            placing && "cursor-crosshair",
          )}
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={onPointerEnd}
          onPointerCancel={onPointerEnd}
          onClick={onClick}
          onKeyDown={onKeyDown}
        >
          <image
            href={layer.radar.imagePath}
            x={0}
            y={0}
            width={IMAGE_SIZE}
            height={IMAGE_SIZE}
          />
          {cones.map((cone) => {
            const at = toPixel(transform, cone.at);
            // The y axis of the image points down.
            const middle = (-cone.yaw * Math.PI) / 180;
            const reach = view.size / 9;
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
          })}
          {paths.map((path) => (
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
          ))}
          {drawing && stroke.length > 0 && (
            <PathLine points={stroke} className={drawing.className} />
          )}
          {lines.map((line) => {
            const from = toPixel(transform, line.from);
            const to = toPixel(transform, line.to);
            return (
              <line
                key={line.id}
                data-line={line.id}
                x1={from.x}
                y1={from.y}
                x2={to.x}
                y2={to.y}
                className="stroke-primary"
                strokeWidth={2.5}
                strokeLinecap="round"
                vectorEffect="non-scaling-stroke"
              />
            );
          })}
          {shown.map((marker) => {
            const pixel = toPixel(transform, marker.position);
            const selected = isSelected(marker);
            // The pictures of the grenades need more room than a dot.
            const fullRadius =
              markerRadius *
              (selected ? 1.4 : 1) *
              (marker.grenade ? 1.4 : 1) *
              (marker.badge?.small ? 0.5 : 1);
            const tag =
              marker.tag ??
              (marker.count !== undefined && marker.count > 1
                ? String(marker.count)
                : undefined);
            const mutedScale = marker.grenade ? 0.75 : 0.6;
            const radius = fullRadius * (marker.muted ? mutedScale : 1);
            return (
              <g
                key={marker.id}
                id={markerId(marker)}
                data-marker={marker.id}
                role="button"
                tabIndex={0}
                aria-label={marker.label}
                aria-pressed={selected}
                className={cn(
                  "group outline-none",
                  onMarkerMove && !marker.fixed
                    ? "cursor-grab"
                    : "cursor-pointer",
                  placing && "pointer-events-none",
                  marker.muted &&
                    "opacity-65 hover:opacity-100 focus-visible:opacity-100",
                  !isOnLayer(marker) && "opacity-50",
                  marker.faded && "opacity-25",
                )}
                onClick={(event) => {
                  event.stopPropagation();
                  onMarkerClick?.(marker);
                }}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    event.stopPropagation();
                    onMarkerClick?.(marker);
                  }
                }}
              >
                <title>{marker.label}</title>
                {marker.grenade ? (
                  <GrenadeShape
                    type={marker.grenade}
                    center={pixel}
                    radius={radius}
                  />
                ) : marker.badge ? (
                  <Badge {...marker.badge} center={pixel} radius={radius} />
                ) : (
                  <circle
                    cx={pixel.x}
                    cy={pixel.y}
                    r={radius}
                    className={
                      marker.muted
                        ? MUTED_DOT
                        : MARKER_STYLES[marker.kind ?? "throw"]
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
                      r={markerRadius * (tag.length > 2 ? 1.4 : 1.05)}
                      className="fill-primary stroke-background"
                      strokeWidth={1}
                      vectorEffect="non-scaling-stroke"
                    />
                    <text
                      x={pixel.x + radius}
                      y={pixel.y - radius}
                      fontSize={markerRadius * 1.5}
                      textAnchor="middle"
                      dominantBaseline="central"
                      className="fill-primary-foreground font-medium"
                    >
                      {tag}
                    </text>
                  </g>
                )}
                {/* Catches clicks in the gaps of a picture and shows the keyboard focus.
                    A muted marker is as easy to hit as any other. */}
                <circle
                  cx={pixel.x}
                  cy={pixel.y}
                  r={fullRadius * 1.2}
                  className="fill-transparent group-focus-visible:stroke-ring"
                  strokeWidth={3}
                  vectorEffect="non-scaling-stroke"
                />
              </g>
            );
          })}
          {/* Drawn a second time instead of moved to the end, which would lose the focus. */}
          {raised.map((marker) => (
            <use
              key={marker.id}
              aria-hidden
              data-raised={marker.id}
              href={`#${markerId(marker)}`}
              className={cn("cursor-pointer", placing && "pointer-events-none")}
              onClick={(event) => {
                event.stopPropagation();
                onMarkerClick?.(marker);
              }}
            />
          ))}
          {placing && (
            // Only for the keyboard; the mouse has its own pointer.
            <g
              data-crosshair
              aria-hidden
              className="pointer-events-none hidden group-focus-visible/map:block"
            >
              {["stroke-black", "stroke-primary"].map((color, index) => (
                <path
                  key={color}
                  d={`M${aim.x - markerRadius * 2} ${aim.y}h${markerRadius * 4}M${aim.x} ${aim.y - markerRadius * 2}v${markerRadius * 4}`}
                  className={color}
                  strokeWidth={5 - index * 3}
                  vectorEffect="non-scaling-stroke"
                />
              ))}
            </g>
          )}
        </svg>
        <div className="absolute right-2 top-2 flex flex-col gap-1">
          <Button
            variant="outline"
            size="icon"
            aria-label="Zoom in"
            disabled={view.size <= MIN_VIEW_SIZE}
            onClick={() => setView((v) => zoomAt(v, BUTTON_ZOOM, center(v)))}
          >
            <Plus />
          </Button>
          <Button
            variant="outline"
            size="icon"
            aria-label="Zoom out"
            disabled={view.size >= IMAGE_SIZE}
            onClick={() =>
              setView((v) => zoomAt(v, 1 / BUTTON_ZOOM, center(v)))
            }
          >
            <Minus />
          </Button>
          <Button
            variant="outline"
            size="icon"
            aria-label="Reset view"
            onClick={() => setView(FULL_VIEW)}
          >
            <RotateCcw />
          </Button>
        </div>
      </div>
    </div>
  );
}

/** A line with a dark edge, which separates it from light parts of a radar. */
function PathLine({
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
