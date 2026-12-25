import type { components } from "@/lib/api/schema";
import { GRENADE_TYPES } from "@/lib/lineups/options";
import type { LineupFormValues } from "@/lib/lineups/schema";

export type DemoThrow = components["schemas"]["DemoThrow"];

/** How many lineups the backend creates at a time (internal/lineups). */
export const MAX_BATCH = 50;

export interface ThrowFilters {
  /** Throws of this player; an empty text means everybody. */
  player: string;
  round?: number;
  /** Throws of any of these types; none means all. */
  types: DemoThrow["grenadeType"][];
}

export const NO_THROW_FILTERS: ThrowFilters = { player: "", types: [] };

export function filterThrows(
  throws: DemoThrow[],
  { player, round, types }: ThrowFilters,
) {
  return throws.filter(
    (t) =>
      (player === "" || t.player === player) &&
      (round === undefined || t.round === round) &&
      (types.length === 0 || types.includes(t.grenadeType)),
  );
}

export const throwLabel = (t: DemoThrow) =>
  `Round ${t.round}, ${t.player}: ${GRENADE_TYPES[t.grenadeType]}`;

/** Far more precise than a player can stand or aim, and never written as 1e-7. */
const toText = (value: number) => String(Math.round(value * 1000) / 1000);

/** The form of the lineup that a throw becomes. */
export function throwToFormValues(t: DemoThrow): LineupFormValues {
  const position = (
    { x, y, z }: DemoThrow["throw"],
    layer: string,
  ): LineupFormValues["throw"] => ({
    x: toText(x),
    y: toText(y),
    z: z === undefined ? "" : toText(z),
    layer,
  });
  return {
    title: `${GRENADE_TYPES[t.grenadeType]} by ${t.player}, round ${t.round}`,
    description: "",
    grenadeType: t.grenadeType,
    side: t.side,
    technique: t.technique,
    strength: t.strength,
    throw: position(t.throw, t.throwLayer),
    target: position(t.target, t.targetLayer),
    pitch: toText(t.pitch),
    yaw: toText(t.yaw),
    tags: "",
  };
}
