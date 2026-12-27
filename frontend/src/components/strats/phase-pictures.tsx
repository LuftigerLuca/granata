import { RadarPicture } from "@/components/radar-map/radar-picture";
import { hasRadar } from "@/components/radar-map/radar-shapes";
import { playerColor } from "@/components/strats/player-badge";
import {
  stratShapes,
  type StratMapData,
} from "@/components/strats/strat-shapes";
import { phaseTitle } from "@/lib/strats/plan";
import type { StratPlan } from "@/lib/strats/schema";

export interface PhaseChoice {
  map: StratMapData;
  plan: StratPlan;
  /** The index of the phase. */
  phase: number;
  /** The slot of the player to highlight; the others are pale. */
  highlighted?: number;
}

/**
 * The still pictures of a phase: one for every layer of the map that it uses, or the first
 * layer if it uses none. There are none for a map without a radar image.
 */
export function phasePictures({ map, plan, phase, highlighted }: PhaseChoice) {
  const { markers, paths, cones, slots } = stratShapes({
    map,
    plan,
    phase,
    highlighted,
  });
  const used = new Set([
    ...markers.map((m) => m.layer),
    ...paths.flatMap((p) => p.points.map(({ layer }) => layer)),
  ]);
  const layers = map.layers.filter(hasRadar);
  const shown = layers.filter((l) => used.has(l.slug));
  // Nobody can point at a grenade on paper, and its color may be missing there, so it has the
  // number of its player.
  const numbered = markers.map((marker) => {
    const slot = marker.grenade && slots.get(marker.id);
    return slot
      ? {
          ...marker,
          tag: String(slot),
          tagColor: { fill: playerColor(slot).fill, text: "fill-black" },
        }
      : marker;
  });

  return (shown.length > 0 ? shown : layers.slice(0, 1)).map((layer) => {
    // A map with a single layer does not need its name.
    const level = map.layers.length > 1 ? layer.name : undefined;
    return {
      layer,
      level,
      picture: (scale: number) => (
        <RadarPicture
          layer={layer}
          markers={numbered}
          paths={paths}
          cones={cones}
          scale={scale}
          label={[map.name, level, phaseTitle(plan, phase)]
            .filter(Boolean)
            .join(", ")}
        />
      ),
    };
  });
}
