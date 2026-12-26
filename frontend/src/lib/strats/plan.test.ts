import { describe, expect, it } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";
import * as plans from "./plan";
import type { StratPhase, StratPlan } from "./schema";

const at = (x: number, y = 0, layer = "default") => ({ x, y, layer });

const phase = (id: string, extra: Partial<StratPhase> = {}): StratPhase => ({
  id,
  name: "",
  note: "",
  moves: [],
  throws: [],
  enemies: [],
  bomb: {},
  ...extra,
});

const move = (slot: number, ...path: ReturnType<typeof at>[]) => ({
  slot,
  note: "",
  path,
});

const planOf = (...phases: StratPhase[]): StratPlan => ({
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: " " },
  ],
  phases,
});

const ids = (plan: StratPlan) => plan.phases.map((p) => p.id);

describe("names", () => {
  it("fall back to a number", () => {
    const plan = planOf(phase("a"), phase("b", { name: "Execute" }));
    expect(plan.players.map(plans.playerName)).toEqual(["Entry", "Player 2"]);
    expect(plan.phases.map(plans.phaseName)).toEqual(["Phase 1", "Execute"]);
  });
});

describe("where the players are", () => {
  const plan = planOf(
    phase("a", { moves: [move(1, at(1), at(2))] }),
    phase("b", { moves: [move(1)] }),
    phase("c", { moves: [move(1, at(3))] }),
  );

  it("starts a phase where the last path ended", () => {
    expect(plans.startOf(plan, 0, 1)).toBeUndefined();
    expect(plans.startOf(plan, 1, 1)).toEqual(at(2));
    expect(plans.startOf(plan, 2, 1)).toEqual(at(2));
    expect(plans.startOf(plan, 2, 2)).toBeUndefined();
  });

  it("follows a change of an earlier phase", () => {
    const changed = plans.drawPath(plan, 0, 1, [at(1), at(500)]);
    expect(plans.pathOf(changed, 0, 1)).toEqual([at(1), at(500)]);
    expect(plans.pathOf(changed, 1, 1)).toEqual([at(500)]);
    expect(plans.pathOf(changed, 2, 1)).toEqual([at(500), at(3)]);
  });

  it("starts a drawn path at the player when it begins there", () => {
    const path = (...drawn: ReturnType<typeof at>[]) =>
      plans.moveOf(plans.drawPath(plan, 1, 1, drawn).phases[1], 1).path;

    expect(path(at(50), at(900))).toEqual([at(900)]);
    expect(path(at(500), at(900))).toEqual([at(500), at(900)]);
    expect(path(at(50, 0, "lower"), at(900))).toHaveLength(2);
  });

  it("extends a path up to the limit", () => {
    const longer = plans.extendPath(plan, 0, 1, [at(7, 0, "lower")]);
    expect(plans.pathOf(longer, 0, 1)).toEqual([
      at(1),
      at(2),
      at(7, 0, "lower"),
    ]);
    const full = plans.extendPath(plan, 0, 1, Array(200).fill(at(9)));
    expect(plans.pathOf(full, 0, 1)).toHaveLength(100);
  });

  it("measures the view angle like the game", () => {
    expect(plans.yawTowards(at(0), at(5))).toBe(0);
    expect(plans.yawTowards(at(0), at(0, 5))).toBe(90);
    expect(plans.yawTowards(at(0), at(0, -5))).toBe(-90);
  });
});

describe("phases", () => {
  const plan = planOf(
    phase("a", { bomb: { carrier: 1 } }),
    phase("b"),
    phase("c"),
  );

  it("are added, moved and removed", () => {
    const added = plans.addPhase(plan, 0);
    expect(ids(added)).toEqual(["a", expect.any(String), "b", "c"]);
    expect(added.phases[1].bomb).toEqual({ carrier: 1 });
    expect(ids(plans.movePhase(plan, 0, 2))).toEqual(["b", "c", "a"]);
    expect(ids(plans.movePhase(plan, 2, 1))).toEqual(["a", "c", "b"]);
    expect(ids(plans.removePhase(plan, 1))).toEqual(["a", "c"]);
  });
});

describe("players", () => {
  it("get the first free slot, up to five", () => {
    const gap = { ...planOf(phase("a")), players: [{ slot: 2, name: "" }] };
    let plan = plans.addPlayer(gap);
    expect(plan.players.map((p) => p.slot)).toEqual([1, 2]);
    for (let i = 0; i < 5; i++) {
      plan = plans.addPlayer(plan);
    }
    expect(plan.players.map((p) => p.slot)).toEqual([1, 2, 3, 4, 5]);
  });

  it("are renamed", () => {
    const plan = plans.renamePlayer(planOf(phase("a")), 2, "AWP");
    expect(plan.players.map((p) => p.name)).toEqual(["Entry", "AWP"]);
  });

  it("take along what they do when they are removed", () => {
    const thrown = {
      id: "t",
      slot: 1,
      grenadeType: "smoke" as const,
      from: at(1),
      to: at(2),
    };
    const plan = planOf(
      phase("a", {
        moves: [move(1, at(1)), move(2, at(2))],
        throws: [thrown, { ...thrown, slot: 2 }],
        bomb: { carrier: 1, planted: at(3) },
      }),
      phase("b", { bomb: { carrier: 2 } }),
    );

    expect(plans.removePlayer(plan, 1)).toEqual({
      players: [{ slot: 2, name: " " }],
      phases: [
        phase("a", {
          moves: [move(2, at(2))],
          throws: [{ ...thrown, slot: 2 }],
          bomb: { planted: at(3) },
        }),
        phase("b", { bomb: { carrier: 2 } }),
      ],
    });
  });
});

describe("throws, enemies and the bomb", () => {
  const lineup = {
    id: "l",
    title: "Window smoke",
    grenadeType: "smoke",
    throw: { x: 1, y: 2, z: 3 },
    throwLayer: "default",
    target: { x: 4, y: 5 },
    targetLayer: "lower",
  } as Lineup;

  it("adds, changes, moves and removes throws", () => {
    let plan = plans.addThrow(planOf(phase("a")), 0, {
      slot: 1,
      grenadeType: "flash",
      from: at(1),
      to: at(2),
    });
    plan = plans.addThrow(plan, 0, { slot: 2, ...plans.fromLineup(lineup) });
    const [first, second] = plan.phases[0].throws;
    expect(second).toEqual({
      id: expect.any(String),
      slot: 2,
      lineupId: "l",
      lineupTitle: "Window smoke",
      grenadeType: "smoke",
      from: at(1, 2),
      to: at(4, 5, "lower"),
    });

    plan = plans.movePlace(plan, 0, { kind: "from", id: first.id }, at(8));
    plan = plans.movePlace(plan, 0, { kind: "to", id: first.id }, at(9));
    expect(plan.phases[0].throws).toEqual([
      { ...first, from: at(8), to: at(9) },
      second,
    ]);
    expect(plans.removeThrow(plan, 0, first.id).phases[0].throws).toEqual([
      second,
    ]);
  });

  it("adds, changes, moves and removes enemies", () => {
    let plan = plans.addEnemy(planOf(phase("a")), 0, at(1));
    plan = plans.addEnemy(plan, 0, at(2));
    const [first, second] = plan.phases[0].enemies;
    plan = plans.changeEnemy(plan, 0, first.id, { text: "AWP" });
    plan = plans.movePlace(plan, 0, { kind: "enemy", id: first.id }, at(3));
    expect(plan.phases[0].enemies).toEqual([
      { id: first.id, text: "AWP", position: at(3) },
      second,
    ]);
    expect(plans.removeEnemy(plan, 0, first.id).phases[0].enemies).toEqual([
      second,
    ]);
  });

  it("moves the bomb and keeps its carrier", () => {
    const plan = plans.changeBomb(planOf(phase("a")), 0, { carrier: 2 });
    expect(
      plans.movePlace(plan, 0, { kind: "bomb" }, at(3)).phases[0].bomb,
    ).toEqual({ carrier: 2, planted: at(3) });
  });
});
