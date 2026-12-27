"use client";

import type { ComponentProps } from "react";
import { RadarMap } from "@/components/radar-map/radar-map";
import {
  stratShapes,
  type StratMapData,
} from "@/components/strats/strat-shapes";
import type { Place } from "@/lib/strats/plan";
import type { Moment } from "@/lib/strats/playback";
import type { LiveSession, StratPlan, StratPoint } from "@/lib/strats/schema";

export type { StratMapData };

interface StratMapProps {
  map: StratMapData;
  plan: StratPlan;
  /** The index of the phase to show. */
  phase: number;
  /** Shows this moment of the phase instead of all of it. */
  moment?: Moment;
  /** The lines of a live session. Those of other phases are left out. */
  sketches?: LiveSession["sketches"];
  /** The slot of the player to highlight; the others are pale. */
  highlighted?: number;
  /** The slot of the player who is selected without hiding the others. */
  selected?: number;
  onSelect: (slot: number) => void;
  /** Makes enemies, the bomb and the ends of throws without a lineup draggable. */
  onMove?: (place: Place, position: StratPoint) => void;
  onDrop?: () => void;
  onMapClick?: (position: StratPoint) => void;
  placing?: string;
  drawing?: ComponentProps<typeof RadarMap>["drawing"];
}

/** A phase of a strat on the radar. */
export function StratMap({
  map,
  plan,
  phase: index,
  moment,
  sketches,
  highlighted,
  selected,
  onSelect,
  onMove,
  ...radar
}: StratMapProps) {
  const { markers, paths, cones, slots, places } = stratShapes({
    map,
    plan,
    phase: index,
    moment,
    sketches,
    highlighted,
    selected,
  });

  return (
    <RadarMap
      layers={map.layers}
      label={`${map.name} radar`}
      markers={markers}
      paths={paths}
      cones={cones}
      onMarkerClick={({ id }) => {
        const slot = slots.get(id);
        if (slot !== undefined) {
          onSelect(slot);
        }
      }}
      onMarkerMove={
        onMove &&
        // Every marker that is not fixed has a place.
        (({ id }, position) => onMove(places.get(id)!, position))
      }
      onMarkerDrop={radar.onDrop}
      onMapClick={radar.onMapClick}
      placing={radar.placing}
      drawing={radar.drawing}
    />
  );
}
