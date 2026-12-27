import {
  Cones,
  MarkerShape,
  Paths,
  type MapCone,
  type MapMarker,
  type MapPath,
  type RadarLayer,
} from "@/components/radar-map/radar-shapes";
import { createTransform, toPixel } from "@/lib/radar/transform";
import { FULL_VIEW, IMAGE_SIZE } from "@/lib/radar/view";
import { cn } from "@/lib/utils";

const TAG_SCALE = 0.7;

/**
 * One layer of a map as a still picture, for paper and images: always the whole radar, and
 * nothing in it can be operated. What is on other layers is pale, as on the map to use.
 */
export function RadarPicture({
  layer,
  markers,
  paths,
  cones,
  scale,
  label,
}: {
  layer: RadarLayer;
  /** Only markers that name their layer. */
  markers: readonly MapMarker[];
  paths: readonly MapPath[];
  cones: readonly MapCone[];
  /** Enlarges the markers, for pictures that are looked at in a small size. */
  scale: number;
  label: string;
}) {
  const transform = createTransform(layer.radar);
  const unit = (IMAGE_SIZE / 64) * scale;
  const { size } = FULL_VIEW;
  return (
    <svg
      role="img"
      aria-label={label}
      viewBox={`0 0 ${size} ${size}`}
      className="block w-full"
    >
      <g data-radar>
        <rect width={size} height={size} className="fill-radar" />
        <image href={layer.radar.imagePath} width={size} height={size} />
      </g>
      <Cones cones={cones} layer={layer} size={size} />
      <Paths paths={paths} layer={layer} />
      {markers.map((marker) => (
        <g
          key={marker.id}
          data-marker={marker.id}
          className={cn(
            marker.layer !== layer.slug && "opacity-50",
            marker.faded && "opacity-25",
          )}
        >
          <MarkerShape
            marker={marker}
            center={toPixel(transform, marker.position)}
            radius={
              unit * (marker.grenade ? 1.4 : marker.badge?.small ? 0.5 : 1)
            }
            // A tag is not taken for a marker of its own.
            unit={unit * TAG_SCALE}
          />
        </g>
      ))}
    </svg>
  );
}
