import { describe, expect, it } from "vitest";
import {
  canPlay,
  FLIGHT_TIME,
  HOLD_TIME,
  momentAt,
  RUN_SPEED,
  THROW_GAP,
  timelineOf,
} from "./playback";
import type { StratPhase, StratPlan, StratPoint } from "./schema";

const at = (seconds: number, y = 0, layer = "default"): StratPoint => ({
  x: seconds * RUN_SPEED,
  y,
  layer,
});
const move = (slot: number, ...path: StratPoint[]) => ({
  slot,
  note: "",
  path,
});
const thrown = (id: string, from: StratPoint, slot = 1) => ({
  id,
  slot,
  grenadeType: "smoke" as const,
  from,
  to: { ...from, y: from.y + 100 },
});
const phase = (extra: Partial<StratPhase> = {}): StratPhase => ({
  id: "p",
  name: "",
  note: "",
  moves: [],
  throws: [],
  enemies: [],
  bomb: {},
  ...extra,
});
const planOf = (...phases: StratPhase[]): StratPlan => ({
  players: [
    { slot: 1, name: "" },
    { slot: 2, name: "" },
  ],
  phases,
});
const starts = (plan: StratPlan, index = 0) =>
  Object.fromEntries(
    timelineOf(plan, index).throws.map((t) => [t.id, t.start]),
  );

describe("the ways", () => {
  const plan = planOf(
    phase({
      moves: [move(1, at(0), at(1), at(3, 0, "lower")), move(2, at(0), at(1))],
    }),
    phase({ moves: [move(2, at(2))] }),
  );

  it("take as long as they are, and the phase as long as the longest", () => {
    const timeline = timelineOf(plan, 0);
    expect(timeline.duration).toBeCloseTo(3 + HOLD_TIME);

    const start = momentAt(timeline, 0).players.get(1)!;
    expect(start.path.at(-1)).toEqual(at(0));
    expect(start.arrived).toBe(false);

    const { players } = momentAt(timeline, 1.5);
    expect(players.get(1)!.path).toHaveLength(3);
    expect(players.get(1)!.path[2].x).toBeCloseTo(1.5 * RUN_SPEED);
    expect(players.get(1)!.path[2].layer).toBe("default");
    expect(players.get(2)).toEqual({ path: [at(0), at(1)], arrived: true });

    const later = momentAt(timeline, 2.5).players.get(1)!;
    expect(later.path.at(-1)!.layer).toBe("lower");
  });

  it("start where the phase before ended", () => {
    const { players } = momentAt(timelineOf(plan, 1), 0);
    expect(players.get(2)!.path.at(-1)).toEqual(at(1));
    expect(players.get(1)).toEqual({
      path: [at(3, 0, "lower")],
      arrived: true,
    });
  });
});

describe("the grenades", () => {
  it("fly when the player passes the place of the throw", () => {
    const plan = planOf(
      phase({
        moves: [move(1, at(0), at(2), at(4))],
        throws: [thrown("late", at(3, 50)), thrown("early", at(1, 50))],
      }),
    );
    const { early, late } = starts(plan);
    expect(early).toBeCloseTo(1);
    expect(late).toBeCloseTo(3);

    const timeline = timelineOf(plan, 0);
    expect([...momentAt(timeline, 0.5).grenades]).toEqual([]);
    const flying = momentAt(timeline, early + FLIGHT_TIME / 2).grenades;
    expect(flying.get("early")!.y).toBeCloseTo(100);
    const landed = momentAt(timeline, 20).grenades;
    expect(landed.get("early")!.y).toBeCloseTo(150);
    expect(landed.size).toBe(2);
    expect(timeline.duration).toBeCloseTo(3 + FLIGHT_TIME + HOLD_TIME);
  });

  it("fly one after the other from the same place, but not for each other", () => {
    const plan = planOf(
      phase({
        throws: [thrown("a", at(1)), thrown("b", at(1)), thrown("c", at(1), 2)],
      }),
    );
    expect(starts(plan)).toEqual({ a: 0, b: THROW_GAP, c: 0 });
  });

  it("prefer the part of the way on the same level", () => {
    const plan = planOf(
      phase({
        moves: [
          move(
            1,
            at(0),
            at(2),
            at(2, 0, "lower"),
            at(2, 0, "lower"),
            at(0, 0, "lower"),
            at(0),
            at(2),
          ),
        ],
        throws: [thrown("below", at(1, 0, "lower"))],
      }),
    );
    expect(starts(plan).below).toBeCloseTo(3);
  });
});

describe("the bomb", () => {
  const planted = at(1);

  it("is planted when its carrier arrives", () => {
    const plan = planOf(
      phase({
        moves: [move(2, at(0), at(2))],
        bomb: { carrier: 2, planted },
      }),
      phase({ moves: [move(2, at(5))], bomb: { carrier: 2, planted } }),
    );
    const timeline = timelineOf(plan, 0);
    expect(momentAt(timeline, 1.9).planted).toBe(false);
    expect(momentAt(timeline, 2.1).planted).toBe(true);
    // It stays in the next phase.
    expect(momentAt(timelineOf(plan, 1), 0).planted).toBe(true);
  });

  it("is there from the start without a carrier", () => {
    const plan = planOf(phase(), phase({ bomb: { planted } }));
    expect(momentAt(timelineOf(plan, 1), 0).planted).toBe(true);
  });
});

describe("canPlay", () => {
  it("needs a way or a grenade", () => {
    expect(canPlay(planOf(phase({ moves: [move(1, at(0))] })))).toBe(false);
    expect(canPlay(planOf(phase({ moves: [move(1, at(0), at(1))] })))).toBe(
      true,
    );
    expect(canPlay(planOf(phase({ throws: [thrown("a", at(0))] })))).toBe(true);
  });
});
