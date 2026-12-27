import type { Lineup } from "@/lib/lineups/schema";
import {
  MAX_PATH_POINTS,
  MAX_PLAYERS,
  type StratMove,
  type StratPhase,
  type StratPlan,
  type StratPlayer,
  type StratPoint,
  type StratThrow,
} from "./schema";

// Reads and changes the plan of a strat. Nothing here changes its arguments.

/** A path that starts within this many game units of the player starts at the player. */
const START_RADIUS = 120;

export const playerName = ({ slot, name }: StratPlayer) =>
  name.trim() || `Player ${slot}`;

export const phaseName = ({ name }: StratPhase, index: number) =>
  name.trim() || `Phase ${index + 1}`;

/** The number and the name of a phase. */
export const phaseTitle = ({ phases }: StratPlan, index: number) =>
  `${index + 1}. ${phaseName(phases[index], index)}`;

/** What a player does in a phase; nothing if there is no entry. */
export function moveOf(phase: StratPhase, slot: number): StratMove {
  return (
    phase.moves.find((m) => m.slot === slot) ?? { slot, note: "", path: [] }
  );
}

/** Where a player stands when a phase begins: where the last path before it ended. */
export function startOf(
  { phases }: StratPlan,
  index: number,
  slot: number,
): StratPoint | undefined {
  return phases
    .slice(0, index)
    .findLast((phase) => moveOf(phase, slot).path.length > 0)
    ?.moves.find((m) => m.slot === slot)
    ?.path.at(-1);
}

/** The way of a player in a phase, from where they stand. A single point means they stay there. */
export function pathOf(
  plan: StratPlan,
  index: number,
  slot: number,
): StratPoint[] {
  const start = startOf(plan, index, slot);
  return [...(start ? [start] : []), ...moveOf(plan.phases[index], slot).path];
}

/** The view angle from one place to another in degrees, as in the game. */
export function yawTowards(from: StratPoint, to: StratPoint) {
  return (Math.atan2(to.y - from.y, to.x - from.x) * 180) / Math.PI;
}

export function changePhase(
  plan: StratPlan,
  index: number,
  change: Partial<StratPhase>,
): StratPlan {
  return {
    ...plan,
    phases: plan.phases.map((p, i) => (i === index ? { ...p, ...change } : p)),
  };
}

export function changeMove(
  plan: StratPlan,
  index: number,
  slot: number,
  change: Partial<StratMove>,
): StratPlan {
  const phase = plan.phases[index];
  return changePhase(plan, index, {
    moves: [
      ...phase.moves.filter((m) => m.slot !== slot),
      { ...moveOf(phase, slot), ...change },
    ],
  });
}

/**
 * Gives a player a new path for a phase. A line that starts at the player begins exactly
 * where they stand, also when that place changes later.
 */
export function drawPath(
  plan: StratPlan,
  index: number,
  slot: number,
  drawn: StratPoint[],
): StratPlan {
  const start = startOf(plan, index, slot);
  const [first, ...rest] = drawn;
  const atPlayer =
    start !== undefined &&
    start.layer === first.layer &&
    Math.hypot(start.x - first.x, start.y - first.y) < START_RADIUS;
  return changeMove(plan, index, slot, { path: atPlayer ? rest : drawn });
}

/** Adds to the path of a player, e.g. on another level of the map. */
export function extendPath(
  plan: StratPlan,
  index: number,
  slot: number,
  drawn: StratPoint[],
): StratPlan {
  const { path } = moveOf(plan.phases[index], slot);
  return changeMove(plan, index, slot, {
    path: [...path, ...drawn].slice(0, MAX_PATH_POINTS),
  });
}

/** Adds a phase after the one with the index. The bomb stays where it is. */
export function addPhase(plan: StratPlan, index: number): StratPlan {
  const phase: StratPhase = {
    id: crypto.randomUUID(),
    name: "",
    note: "",
    moves: [],
    throws: [],
    enemies: [],
    bomb: plan.phases[index].bomb,
  };
  return { ...plan, phases: plan.phases.toSpliced(index + 1, 0, phase) };
}

export function movePhase(
  plan: StratPlan,
  from: number,
  to: number,
): StratPlan {
  return {
    ...plan,
    phases: plan.phases.toSpliced(from, 1).toSpliced(to, 0, plan.phases[from]),
  };
}

export function removePhase(plan: StratPlan, index: number): StratPlan {
  return { ...plan, phases: plan.phases.toSpliced(index, 1) };
}

/** Adds a player with the first slot that is free. */
export function addPlayer(plan: StratPlan): StratPlan {
  const slots = Array.from({ length: MAX_PLAYERS }, (_, i) => i + 1);
  const free = slots.filter((s) => !plan.players.some((p) => p.slot === s));
  const added = free.slice(0, 1).map((slot) => ({ slot, name: "" }));
  return {
    ...plan,
    players: [...plan.players, ...added].sort((a, b) => a.slot - b.slot),
  };
}

export function renamePlayer(
  plan: StratPlan,
  slot: number,
  name: string,
): StratPlan {
  return {
    ...plan,
    players: plan.players.map((p) => (p.slot === slot ? { slot, name } : p)),
  };
}

/** Removes a player with everything they do. */
export function removePlayer(plan: StratPlan, slot: number): StratPlan {
  return {
    players: plan.players.filter((p) => p.slot !== slot),
    phases: plan.phases.map((phase) => ({
      ...phase,
      moves: phase.moves.filter((m) => m.slot !== slot),
      throws: phase.throws.filter((t) => t.slot !== slot),
      bomb:
        phase.bomb.carrier === slot
          ? { planted: phase.bomb.planted }
          : phase.bomb,
    })),
  };
}

/** What a throw takes over from a lineup. */
export function fromLineup(lineup: Lineup) {
  return {
    lineupId: lineup.id,
    lineupTitle: lineup.title,
    grenadeType: lineup.grenadeType,
    from: { x: lineup.throw.x, y: lineup.throw.y, layer: lineup.throwLayer },
    to: { x: lineup.target.x, y: lineup.target.y, layer: lineup.targetLayer },
  };
}

export function addThrow(
  plan: StratPlan,
  index: number,
  added: Omit<StratThrow, "id">,
): StratPlan {
  return changePhase(plan, index, {
    throws: [
      ...plan.phases[index].throws,
      { ...added, id: crypto.randomUUID() },
    ],
  });
}

export function changeThrow(
  plan: StratPlan,
  index: number,
  id: string,
  change: Partial<StratThrow>,
): StratPlan {
  return changePhase(plan, index, {
    throws: plan.phases[index].throws.map((t) =>
      t.id === id ? { ...t, ...change } : t,
    ),
  });
}

export function removeThrow(
  plan: StratPlan,
  index: number,
  id: string,
): StratPlan {
  return changePhase(plan, index, {
    throws: plan.phases[index].throws.filter((t) => t.id !== id),
  });
}

export function addEnemy(
  plan: StratPlan,
  index: number,
  position: StratPoint,
): StratPlan {
  return changePhase(plan, index, {
    enemies: [
      ...plan.phases[index].enemies,
      { id: crypto.randomUUID(), position, text: "" },
    ],
  });
}

export function changeEnemy(
  plan: StratPlan,
  index: number,
  id: string,
  change: { position?: StratPoint; text?: string },
): StratPlan {
  return changePhase(plan, index, {
    enemies: plan.phases[index].enemies.map((e) =>
      e.id === id ? { ...e, ...change } : e,
    ),
  });
}

export function removeEnemy(
  plan: StratPlan,
  index: number,
  id: string,
): StratPlan {
  return changePhase(plan, index, {
    enemies: plan.phases[index].enemies.filter((e) => e.id !== id),
  });
}

export function changeBomb(
  plan: StratPlan,
  index: number,
  change: StratPhase["bomb"],
): StratPlan {
  return changePhase(plan, index, {
    bomb: { ...plan.phases[index].bomb, ...change },
  });
}

/** Something on the map that can be dragged. */
export type Place =
  { kind: "from" | "to" | "enemy"; id: string } | { kind: "bomb" };

export function movePlace(
  plan: StratPlan,
  index: number,
  place: Place,
  position: StratPoint,
): StratPlan {
  switch (place.kind) {
    case "bomb":
      return changeBomb(plan, index, { planted: position });
    case "enemy":
      return changeEnemy(plan, index, place.id, { position });
    default:
      return changeThrow(plan, index, place.id, { [place.kind]: position });
  }
}
