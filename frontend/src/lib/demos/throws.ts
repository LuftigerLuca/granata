import type { components } from "@/lib/api/schema";
import { GRENADE_TYPES } from "@/lib/lineups/options";
import type { LineupFormValues } from "@/lib/lineups/schema";

export type DemoThrow = components["schemas"]["DemoThrow"];

/** What a throw is compared with the library. */
export type ThrowStatus = "hit" | "missed" | "unknown";

export const THROW_STATUSES: Record<ThrowStatus, string> = {
  hit: "Known, on target",
  missed: "Known, missed",
  unknown: "Not in the library",
};

export function statusOf({ match }: DemoThrow): ThrowStatus {
  if (!match) {
    return "unknown";
  }
  return match.hit ? "hit" : "missed";
}

/** How many throws have which status, in a sentence. */
export function summarize(throws: DemoThrow[]) {
  const count = (status: ThrowStatus) =>
    throws.filter((t) => statusOf(t) === status).length;
  const missed = count("missed");
  const known = count("hit") + missed;
  return `${known} of ${throws.length} throws are known lineups${known > 0 ? `, ${missed} of them missed` : ""}.`;
}

/** Whether the player moved; then the demo does not tell where the lineup starts. */
export const isMoving = ({ technique }: DemoThrow) =>
  technique === "walk" || technique === "run" || technique === "run_jump";

/** How many lineups the backend creates at a time (internal/lineups). */
export const MAX_BATCH = 50;

export interface ThrowFilters {
  /** Throws of this player; an empty text means everybody. */
  player: string;
  round?: number;
  /** Throws of any of these types; none means all. */
  types: DemoThrow["grenadeType"][];
  /** Throws with any of these statuses; none means all. */
  statuses: ThrowStatus[];
}

export const NO_THROW_FILTERS: ThrowFilters = {
  player: "",
  types: [],
  statuses: [],
};

export function filterThrows(
  throws: DemoThrow[],
  { player, round, types, statuses }: ThrowFilters,
) {
  return throws.filter(
    (t) =>
      (player === "" || t.player === player) &&
      (round === undefined || t.round === round) &&
      (types.length === 0 || types.includes(t.grenadeType)) &&
      (statuses.length === 0 || statuses.includes(statusOf(t))),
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
