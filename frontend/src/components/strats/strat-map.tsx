"use client";

import type { ComponentProps } from "react";
import { playerColor } from "@/components/strats/player-badge";
import {
  RadarMap,
  type MapCone,
  type MapLayer,
  type MapMarker,
  type MapPath,
} from "@/components/radar-map/radar-map";
import { GRENADE_TYPES } from "@/lib/lineups/options";
import { moveOf, pathOf, playerName, type Place } from "@/lib/strats/plan";
import type { Moment } from "@/lib/strats/playback";
import type { LiveSession, StratPlan, StratPoint } from "@/lib/strats/schema";

export interface StratMapData {
  slug: string;
  name: string;
  layers: MapLayer[];
}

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
  sketches = [],
  highlighted,
  selected,
  onSelect,
  onMove,
  ...radar
}: StratMapProps) {
  const phase = plan.phases[index];
  const levelOf = ({ layer }: StratPoint) =>
    map.layers.length > 1
      ? ` on ${map.layers.find((l) => l.slug === layer)?.name ?? layer}`
      : "";

  const paths: MapPath[] = [];
  const cones: MapCone[] = [];
  const markers: MapMarker[] = [];
  /** What a click on a marker selects and what dragging it moves. */
  const slots = new Map<string, number>();
  const places = new Map<string, Place>();

  phase.enemies.forEach(({ id, position, text }, i) => {
    places.set(id, { kind: "enemy", id });
    markers.push({
      id,
      label: `Enemy ${i + 1}${text && `: ${text}`}${levelOf(position)}`,
      position,
      layer: position.layer,
      everyLayer: true,
      badge: {
        shape: "diamond",
        text: String(i + 1),
        className: "fill-destructive",
      },
    });
  });

  const { carrier, planted } = phase.bomb;
  if (planted && (moment?.planted ?? true)) {
    places.set("bomb", { kind: "bomb" });
    markers.push({
      id: "bomb",
      label: `The bomb is planted here${levelOf(planted)}`,
      position: planted,
      layer: planted.layer,
      everyLayer: true,
      badge: { shape: "square", text: "C4", className: "fill-primary" },
    });
  }

  for (const player of plan.players) {
    const { slot } = player;
    const name = playerName(player);
    const color = playerColor(slot);
    const faded = highlighted !== undefined && highlighted !== slot;
    const route = pathOf(plan, index, slot);
    const { path, arrived } = moment?.players.get(slot) ?? {
      path: route,
      arrived: true,
    };
    const position = path.at(-1);

    for (const thrown of phase.throws.filter((t) => t.slot === slot)) {
      const { id, grenadeType, from, lineupId, lineupTitle } = thrown;
      const to = moment ? moment.grenades.get(id) : thrown.to;
      if (!to) {
        continue; // not thrown yet
      }
      const what = `${lineupTitle ?? GRENADE_TYPES[grenadeType]} of ${name}`;
      paths.push({
        id: `throw ${id}`,
        points: [from, to],
        className: color.stroke,
        dashed: true,
        faded,
      });
      const ends = [
        {
          kind: "from" as const,
          at: from,
          label: `${what} is thrown from here`,
          look: {
            badge: {
              shape: "circle" as const,
              className: color.fill,
              small: true,
            },
          },
        },
        {
          kind: "to" as const,
          at: to,
          label: `${what} lands here`,
          look: { grenade: grenadeType },
        },
      ];
      for (const { kind, at, label, look } of ends) {
        const marker = `${kind} ${id}`;
        slots.set(marker, slot);
        places.set(marker, { kind, id });
        markers.push({
          id: marker,
          label: label + levelOf(at),
          position: at,
          layer: at.layer,
          everyLayer: true,
          fixed: lineupId !== undefined,
          faded,
          ...look,
        });
      }
    }

    if (!position) {
      continue;
    }
    if (!arrived) {
      paths.push({
        id: `route ${slot}`,
        points: route,
        className: color.stroke,
        faded: true,
      });
    }
    if (path.length > 1) {
      paths.push({
        id: `path ${slot}`,
        points: path,
        className: color.stroke,
        faded,
      });
    }
    const { view } = moveOf(phase, slot);
    if (view !== undefined && arrived) {
      cones.push({
        id: `view ${slot}`,
        at: position,
        yaw: view,
        className: color.fill,
        faded,
      });
    }
    const marker = `player ${slot}`;
    slots.set(marker, slot);
    markers.push({
      id: marker,
      label: `${name}${carrier === slot ? " with the bomb" : ""}${levelOf(position)}`,
      position,
      layer: position.layer,
      everyLayer: true,
      fixed: true,
      faded,
      selected: slot === (highlighted ?? selected),
      badge: { shape: "circle", text: String(slot), className: color.fill },
      tag: carrier === slot ? "C4" : undefined,
    });
  }

  for (const { id, points } of sketches.filter((s) => s.phase === phase.id)) {
    paths.push({ id: `sketch ${id}`, points, className: "stroke-sketch" });
  }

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
