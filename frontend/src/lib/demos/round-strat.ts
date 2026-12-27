import type { components } from "@/lib/api/schema";
import { distanceToLine } from "@/lib/radar/paths";
import { playerName } from "@/lib/strats/plan";
import { between } from "@/lib/strats/playback";
import {
  MAX_PATH_POINTS,
  MAX_PHASES,
  MAX_PLAYERS,
  MAX_THROWS,
  type StratMove,
  type StratPhase,
  type StratPlan,
  type StratPlayer,
  type StratPoint,
} from "@/lib/strats/schema";

// Makes a strat of a round of a demo. All times are in seconds since the end of the freeze time.

type Schemas = components["schemas"];
export type DemoRound = Schemas["DemoRound"];
export type DemoRoundDetails = Schemas["DemoRoundDetails"];
type RoundPlayer = Schemas["DemoRoundPlayer"];
type RoundPoint = Schemas["DemoRoundPoint"];

/** The proposed length of a phase. */
const PHASE_SECONDS = 20;
/** The proposal has no shorter phases than this next to the plant and at the end. */
const SHORTEST_PROPOSAL = 5;
/** How far a path may be from the real one, in game units. A player is 32 units wide. */
const TOLERANCE = 20;
/** Who stays within this distance does not move. */
const STAY_RADIUS = 40;

/** A time of the round, e.g. "1:05". */
export const clock = (seconds: number) =>
  `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, "0")}`;

/** Where to divide a round: at regular times, and after the bomb was planted. */
export function proposeCuts({ duration, planted }: DemoRound): number[] {
  // The plant can add a phase, so the regular ones leave room for it.
  const step = Math.max(PHASE_SECONDS, Math.ceil(duration / (MAX_PHASES - 1)));
  const cuts: number[] = [];
  for (let at = step; at < duration - SHORTEST_PROPOSAL; at += step) {
    cuts.push(at);
  }
  // The next full second, so that the plant is still in the phase before.
  const plant = planted === undefined ? Infinity : Math.ceil(planted);
  if (plant >= duration) {
    return cuts;
  }
  return [
    ...cuts.filter((at) => Math.abs(at - plant) >= SHORTEST_PROPOSAL),
    plant,
  ].sort((a, b) => a - b);
}

/** The cuts that somebody typed, or null when they do not divide the round. */
export function parseCuts(texts: string[], duration: number): number[] | null {
  const cuts = texts.map((text) => (/^\d+$/.test(text) ? Number(text) : NaN));
  const valid = cuts.every((at, i) => at > (cuts[i - 1] ?? 0) && at < duration);
  return valid ? cuts : null;
}

/**
 * A plan has to have its own ids, but they only have to differ inside of it. Counting keeps the
 * conversion free of side effects.
 */
const idOf = (kind: number, index: number) =>
  `00000000-0000-4000-8000-${String(kind).padStart(4, "0")}${String(index).padStart(8, "0")}`;

/** An angle in degrees in the range from -180 to 180. */
const normalized = (degrees: number) =>
  ((((degrees + 180) % 360) + 360) % 360) - 180;

/** Where a player was at a time. Before and after the path it is its nearest end. */
function pointAt(path: RoundPoint[], time: number): RoundPoint {
  const next = path.findIndex((p) => p.time > time);
  if (next <= 0) {
    return next === 0 ? path[0] : path[path.length - 1];
  }
  const [a, b] = [path[next - 1], path[next]];
  const part = (time - a.time) / (b.time - a.time);
  return {
    time,
    at: between(a.at, b.at, part),
    // The shorter way around: from 170 to -170 degrees it is 20 and not 340.
    yaw: normalized(a.yaw + normalized(b.yaw - a.yaw) * part),
  };
}

/** The points that matter, the most important ones first if there are too many of them. */
function thin(points: StratPoint[], max: number) {
  const changesLevel = (i: number) =>
    points[i].layer !== points[i - 1].layer ||
    points[i].layer !== points[i + 1].layer;
  const kept = [0, points.length - 1];
  for (;;) {
    let worst = { error: TOLERANCE, index: 0, after: 0 };
    for (let k = 1; k < kept.length; k++) {
      for (let i = kept[k - 1] + 1; i < kept[k]; i++) {
        const error = changesLevel(i)
          ? Infinity
          : distanceToLine(points[i], points[kept[k - 1]], points[kept[k]]);
        if (error > worst.error) {
          worst = { error, index: i, after: k };
        }
      }
    }
    if (worst.index === 0 || kept.length === max) {
      return {
        path: kept.map((i) => points[i]),
        complete: worst.index === 0,
      };
    }
    kept.splice(worst.after, 0, worst.index);
  }
}

const rounded = ({ x, y, layer }: StratPoint): StratPoint => ({
  x: Math.round(x),
  y: Math.round(y),
  layer,
});

const isSamePlace = (a: StratPoint, b: StratPoint) =>
  a.x === b.x && a.y === b.y && a.layer === b.layer;

/** The way of a player through the phases that end at `ends`. */
function movesOf(slot: number, { path, died }: RoundPlayer, ends: number[]) {
  const last = path[path.length - 1].time;
  /** Where the paths so far end, which is where the next one starts. */
  let position: StratPoint | undefined;
  return ends.map((end, i) => {
    const start = ends[i - 1] ?? 0;
    if (i > 0 && last <= start) {
      return null; // dead, or gone
    }
    const goal = pointAt(path, end);
    const way = [
      position ?? pointAt(path, 0).at,
      ...path.filter((p) => p.time > start && p.time < end).map((p) => p.at),
      goal.at,
    ]
      .map(rounded)
      .filter((p, k, all) => k === 0 || !isSamePlace(p, all[k - 1]));
    const [from] = way;
    const stays = way.every(
      (p) =>
        p.layer === from.layer &&
        Math.hypot(p.x - from.x, p.y - from.y) < STAY_RADIUS,
    );
    // The first path begins with the start; the others leave out what the one before has.
    const known = position ? 1 : 0;
    const { path: kept, complete } = stays
      ? { path: [from], complete: true }
      : thin(way, MAX_PATH_POINTS + known);
    position = kept[kept.length - 1];
    const move: StratMove = {
      slot,
      note:
        died !== undefined && died <= end ? `Dies after ${clock(died)}.` : "",
      path: kept.slice(known),
      view: Math.round(goal.yaw),
    };
    return { move, complete };
  });
}

export interface RoundStrat {
  plan: StratPlan;
  /** Who is who. The plan does not have the names, because everybody can read a strat. */
  players: { slot: StratPlayer; name: string }[];
  /** What did not fit into a strat. */
  omissions: string[];
}

/** Makes a strat of what one side did in a round, divided into phases at the cuts. */
export function roundToStrat(
  { round, players, throws, plantedAt }: DemoRoundDetails,
  side: Schemas["TeamSide"],
  cuts: number[],
): RoundStrat {
  const omissions: string[] = [];
  const team = players.filter((p) => p.side === side);
  const members = team.slice(0, MAX_PLAYERS).map((player, i) => ({
    player,
    slot: { slot: i + 1, name: "" },
  }));
  for (const { name } of team.slice(MAX_PLAYERS)) {
    omissions.push(
      `${name} is left out, because a strat has at most ${MAX_PLAYERS} players.`,
    );
  }

  const ends = [...cuts, round.duration];
  const ways = members.map(({ player, slot }) =>
    movesOf(slot.slot, player, ends),
  );
  let thrown = 0;
  const phases = ends.map((end, index): StratPhase => {
    const start = ends[index - 1] ?? 0;
    const final = index === ends.length - 1;
    const phase: StratPhase = {
      id: idOf(1, index),
      name: `${clock(start)}–${clock(end)}`,
      note: "",
      moves: [],
      throws: [],
      enemies: [],
      bomb: {},
    };
    /** When the player who has the bomb last in this phase got it. */
    let carriedFrom = -Infinity;
    members.forEach(({ player, slot }, i) => {
      const where = `${playerName(slot)} in phase ${index + 1}`;
      const way = ways[i][index];
      if (way) {
        phase.moves.push(way.move);
        if (!way.complete) {
          omissions.push(
            `The path of ${where} is less exact, because it can have at most ${MAX_PATH_POINTS} points.`,
          );
        }
      }
      const own = throws.filter(
        (t) =>
          t.playerId === player.id &&
          t.time >= start &&
          (t.time < end || final),
      );
      for (const { grenadeType, from, to, match } of own.slice(0, MAX_THROWS)) {
        phase.throws.push({
          id: idOf(2, thrown++),
          slot: slot.slot,
          grenadeType,
          from: rounded(from),
          to: rounded(to),
          // The strat takes the places of a lineup, so a throw that missed stays on its own.
          ...(match?.hit && {
            lineupId: match.lineupId,
            lineupTitle: match.title,
          }),
        });
      }
      if (own.length > MAX_THROWS) {
        omissions.push(
          `${own.length - MAX_THROWS} grenades of ${where} are left out, because a player can throw at most ${MAX_THROWS}.`,
        );
      }
      for (const span of player.carried) {
        if (span.from < end && span.to > start && span.from > carriedFrom) {
          carriedFrom = span.from;
          phase.bomb.carrier = slot.slot;
        }
      }
    });
    if (plantedAt && round.planted! <= end) {
      phase.bomb.planted = rounded(plantedAt);
    }
    return phase;
  });

  return {
    plan: { players: members.map(({ slot }) => slot), phases },
    players: members.map(({ player, slot }) => ({ slot, name: player.name })),
    omissions,
  };
}

/** The address of the page that makes a strat of a round. */
export const roundPath = (
  demo: string,
  { round, side }: { round: number; side: Schemas["TeamSide"] },
) => `/demos/${demo}/strat?round=${round}&side=${side}`;
