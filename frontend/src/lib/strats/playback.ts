import { pathOf } from "./plan";
import type { StratPlan, StratPoint } from "./schema";

// Works out who is where at which moment of a phase. All times are in seconds, all distances in
// game units as seen from above, because a path has no height.

/** How far a player runs in a second with an AK-47 in the hand. */
export const RUN_SPEED = 215;
/** The least time between two grenades of a player. */
export const THROW_GAP = 1;
export const FLIGHT_TIME = 1.5;
/** How long everything stays as it is at the end of a phase. */
export const HOLD_TIME = 1;

interface PlayerTimeline {
  slot: number;
  path: StratPoint[];
  /** When the player is at each point of the path. */
  times: number[];
}

interface ThrowTimeline {
  id: string;
  from: StratPoint;
  to: StratPoint;
  start: number;
}

export interface Timeline {
  players: PlayerTimeline[];
  throws: ThrowTimeline[];
  /** When the planted bomb appears. */
  planted: number;
  duration: number;
}

/** What a phase looks like at one moment. */
export interface Moment {
  /** By slot: the way so far, which ends where the player is, and whether it is the whole way. */
  players: Map<number, { path: StratPoint[]; arrived: boolean }>;
  /** By id: where the grenades are that have been thrown. */
  grenades: Map<string, StratPoint>;
  planted: boolean;
}

const distance = (a: StratPoint, b: StratPoint) =>
  Math.hypot(b.x - a.x, b.y - a.y);

/** The point at a part of the way between two others. The level changes half way. */
export function between(
  a: StratPoint,
  b: StratPoint,
  part: number,
): StratPoint {
  return {
    x: a.x + (b.x - a.x) * part,
    y: a.y + (b.y - a.y) * part,
    layer: part < 0.5 ? a.layer : b.layer,
  };
}

function arrivalTimes(path: StratPoint[]) {
  let time = 0;
  return path.map((point, i) => {
    time += i === 0 ? 0 : distance(path[i - 1], point) / RUN_SPEED;
    return time;
  });
}

/** When a player comes closest to a place, on its level if the path is there at all. */
function closestTime({ path, times }: PlayerTimeline, place: StratPoint) {
  let best = { sameLevel: false, distance: Infinity, time: 0 };
  path.slice(1).forEach((to, i) => {
    const from = path[i];
    const length = distance(from, to);
    const along =
      length === 0
        ? 0
        : ((place.x - from.x) * (to.x - from.x) +
            (place.y - from.y) * (to.y - from.y)) /
          length ** 2;
    const part = Math.min(1, Math.max(0, along));
    const candidate = {
      sameLevel: from.layer === place.layer || to.layer === place.layer,
      distance: distance(between(from, to, part), place),
      time: times[i] + part * (times[i + 1] - times[i]),
    };
    const better =
      candidate.sameLevel === best.sameLevel
        ? candidate.distance < best.distance
        : candidate.sameLevel;
    if (better) {
      best = candidate;
    }
  });
  return best.time;
}

/** The course of a phase. */
export function timelineOf(plan: StratPlan, index: number): Timeline {
  const phase = plan.phases[index];
  const players = plan.players.map(({ slot }) => {
    const path = pathOf(plan, index, slot);
    return { slot, path, times: arrivalTimes(path) };
  });

  const throws = players.flatMap((player) => {
    let free = 0;
    return phase.throws
      .filter((t) => t.slot === player.slot)
      .map((t) => ({ ...t, start: closestTime(player, t.from) }))
      .sort((a, b) => a.start - b.start)
      .map(({ id, from, to, start }) => {
        const actual = Math.max(start, free);
        free = actual + THROW_GAP;
        return { id, from, to, start: actual };
      });
  });

  const arrival = (slot?: number) =>
    players.find((p) => p.slot === slot)?.times.at(-1) ?? 0;
  // A bomb that was planted in an earlier phase is there from the start.
  const before = index > 0 && plan.phases[index - 1].bomb.planted !== undefined;
  return {
    players,
    throws,
    planted: before ? 0 : arrival(phase.bomb.carrier),
    duration:
      HOLD_TIME +
      Math.max(
        0,
        ...players.map((p) => arrival(p.slot)),
        ...throws.map((t) => t.start + FLIGHT_TIME),
      ),
  };
}

/** Whether there is anything to play in a strat. */
export const canPlay = (plan: StratPlan) =>
  plan.phases.some(
    (phase, index) =>
      phase.throws.length > 0 ||
      plan.players.some(({ slot }) => pathOf(plan, index, slot).length > 1),
  );

export function momentAt(timeline: Timeline, time: number): Moment {
  return {
    players: new Map<number, { path: StratPoint[]; arrived: boolean }>(
      timeline.players.map(({ slot, path, times }) => {
        const next = times.findIndex((t) => t > time);
        if (next === -1) {
          return [slot, { path, arrived: true }];
        }
        const [from, to] = [times[next - 1], times[next]];
        const here = between(
          path[next - 1],
          path[next],
          (time - from) / (to - from),
        );
        return [slot, { path: [...path.slice(0, next), here], arrived: false }];
      }),
    ),
    grenades: new Map(
      timeline.throws
        .filter((t) => t.start <= time)
        .map(({ id, from, to, start }) => [
          id,
          between(from, to, Math.min(1, (time - start) / FLIGHT_TIME)),
        ]),
    ),
    planted: timeline.planted <= time,
  };
}
