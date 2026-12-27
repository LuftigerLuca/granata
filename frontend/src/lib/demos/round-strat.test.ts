import { describe, expect, it } from "vitest";
import {
  clock,
  parseCuts,
  proposeCuts,
  roundPath,
  roundToStrat,
  type DemoRoundDetails,
} from "./round-strat";

type Player = DemoRoundDetails["players"][number];
type Throw = DemoRoundDetails["throws"][number];

const at = (x: number, y = 0, layer = "default") => ({ x, y, layer });

/** A player who is at the places at the times. */
const player = (
  id: number,
  path: [time: number, x: number, y?: number, layer?: string, yaw?: number][],
  more: Partial<Player> = {},
): Player => ({
  id,
  name: `name ${id}`,
  side: "t",
  carried: [],
  path: path.map(([time, x, y, layer, yaw = 0]) => ({
    time,
    at: at(x, y, layer),
    yaw,
  })),
  ...more,
});

const thrown = (playerId: number, time: number, from = at(1.4)): Throw => ({
  playerId,
  time,
  grenadeType: "smoke",
  from,
  to: at(500),
});

const round = (
  players: Player[],
  more: Partial<DemoRoundDetails> = {},
): DemoRoundDetails => ({
  round: { number: 3, duration: 60 },
  players,
  throws: [],
  ...more,
});

/** The paths of the only player, phase by phase. */
const pathsOf = (details: DemoRoundDetails, cuts: number[]) =>
  roundToStrat(details, "t", cuts).plan.phases.map((p) => p.moves[0]?.path);

it("clock", () => {
  expect([0, 9.9, 65, 600].map(clock)).toEqual([
    "0:00",
    "0:09",
    "1:05",
    "10:00",
  ]);
});

it("roundPath", () => {
  expect(roundPath("7", { round: 3, side: "ct" })).toBe(
    "/demos/7/strat?round=3&side=ct",
  );
});

describe("proposeCuts", () => {
  it.each([
    ["a short round", 24, undefined, []],
    ["regular phases", 70.5, undefined, [20, 40, 60]],
    ["no short rest", 64, undefined, [20, 40]],
    ["a cut at the plant", 70, 49.2, [20, 40, 50, 60]],
    ["the plant instead of a cut next to it", 70, 42.5, [20, 43, 60]],
    ["a plant right before the end", 24.5, 24.2, []],
  ])("%s", (_, duration, planted, cuts) => {
    expect(proposeCuts({ number: 1, duration, planted })).toEqual(cuts);
  });

  it("never proposes more phases than fit into a strat", () => {
    for (const duration of [379, 380, 400, 1000, 3601]) {
      const cuts = proposeCuts({
        number: 1,
        duration,
        planted: duration / 2 + 7,
      });
      expect(cuts.length).toBeLessThan(20);
      expect(cuts.length).toBeGreaterThan(15);
    }
  });
});

describe("parseCuts", () => {
  it.each([
    [
      ["20", "40"],
      [20, 40],
    ],
    [[], []],
    [["40", "20"], null],
    [["20", "20"], null],
    [["0"], null],
    [["60"], null],
    [[""], null],
    [["1.5"], null],
    [["-5"], null],
  ])("%j", (texts, cuts) => {
    expect(parseCuts(texts, 60)).toEqual(cuts);
  });
});

describe("roundToStrat", () => {
  it("takes the players of the side, without their names", () => {
    const { plan, players, omissions } = roundToStrat(
      round([
        player(4, [[0, 0]]),
        player(5, [[0, 0]], { side: "ct" }),
        player(6, [[0, 0]]),
      ]),
      "t",
      [],
    );

    expect(plan.players).toEqual([
      { slot: 1, name: "" },
      { slot: 2, name: "" },
    ]);
    expect(JSON.stringify(plan)).not.toContain("name 4");
    expect(players.map(({ slot, name }) => [slot.slot, name])).toEqual([
      [1, "name 4"],
      [2, "name 6"],
    ]);
    expect(omissions).toEqual([]);
  });

  it("divides a way at the cuts, and each path goes on where the last one ended", () => {
    const details = round([
      player(1, [
        [0, 0],
        [30, 3000.4],
        [60, 3000, 3000],
      ]),
    ]);

    expect(pathsOf(details, [20, 40])).toEqual([
      [at(0), at(2000)],
      [at(3000), at(3000, 1000)],
      [at(3000, 3000)],
    ]);
    expect(
      roundToStrat(details, "t", [20, 40]).plan.phases.map((p) => p.name),
    ).toEqual(["0:00–0:20", "0:20–0:40", "0:40–1:00"]);
  });

  it("whoever stays has no path but looks somewhere", () => {
    const { plan } = roundToStrat(
      round([
        player(1, [
          [0, 0, 0, "default", 170],
          [40, 30, 0, "default", -170],
        ]),
      ]),
      "t",
      [20],
    );
    expect(plan.phases.map((p) => p.moves)).toEqual([
      [{ slot: 1, note: "", path: [at(0)], view: -180 }],
      [{ slot: 1, note: "", path: [], view: -170 }],
    ]);
  });

  it("a path ends with the death", () => {
    const { plan } = roundToStrat(
      round([
        player(
          1,
          [
            [0, 0],
            [30, 3000],
          ],
          { died: 30 },
        ),
      ]),
      "t",
      [20, 40],
    );
    expect(plan.phases.map((p) => p.moves[0])).toEqual([
      { slot: 1, note: "", path: [at(0), at(2000)], view: 0 },
      { slot: 1, note: "Dies after 0:30.", path: [at(3000)], view: 0 },
      undefined,
    ]);
  });

  it("a player who came later starts where they appeared", () => {
    const late = player(1, [
      [10, 500],
      [60, 5500],
    ]);
    expect(pathsOf(round([late]), [])).toEqual([[at(500), at(5500)]]);
  });

  it("leaves out points that do not matter but keeps the changes of the level", () => {
    const details = round([
      player(1, [
        [0, 0],
        [10, 1000, 15],
        [20, 2000],
        [21, 2100, 0, "lower"],
        [30, 3000, 0, "lower"],
        [40, 4000, 0, "lower"],
        [50, 4000, 1000, "lower"],
      ]),
    ]);
    expect(pathsOf(details, [])).toEqual([
      [
        at(0),
        at(2000),
        at(2100, 0, "lower"),
        at(4000, 0, "lower"),
        at(4000, 1000, "lower"),
      ],
    ]);
  });

  it("a short way to another level is a way", () => {
    const ladder = player(1, [
      [0, 0],
      [5, 10, 0, "lower"],
    ]);
    expect(pathsOf(round([ladder]), [])).toEqual([[at(0), at(10, 0, "lower")]]);
  });

  it("says when a path has too many points, also in a later phase", () => {
    const zigzag = Array.from(
      { length: 241 },
      (_, i): [number, number, number] => [i / 4, i * 50, (i % 2) * 200],
    );
    const { plan, omissions } = roundToStrat(
      round([player(1, zigzag)]),
      "t",
      [30],
    );

    const paths = plan.phases.map((p) => p.moves[0].path);
    expect(paths.map((path) => path.length)).toEqual([100, 100]);
    expect(paths[1].at(-1)).toEqual(at(12000));
    expect(omissions).toEqual([
      "The path of Player 1 in phase 1 is less exact, because it can have at most 100 points.",
      "The path of Player 1 in phase 2 is less exact, because it can have at most 100 points.",
    ]);
  });

  it("puts every throw into its phase", () => {
    const { plan } = roundToStrat(
      round([player(1, [[0, 0]]), player(2, [[0, 0]], { side: "ct" })], {
        throws: [thrown(1, 5), thrown(2, 6), thrown(1, 20), thrown(1, 60)],
      }),
      "t",
      [20],
    );

    expect(plan.phases.map((p) => p.throws.length)).toEqual([1, 2]);
    expect(plan.phases[0].throws[0]).toMatchObject({
      slot: 1,
      grenadeType: "smoke",
      from: at(1),
      to: at(500),
    });
    const ids = [
      ...plan.phases.map((p) => p.id),
      ...plan.phases.flatMap((p) => p.throws.map((t) => t.id)),
    ];
    expect(new Set(ids).size).toBe(5);
    for (const id of ids) {
      expect(id).toMatch(/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/);
    }
  });

  it("links the throws that hit the target of a lineup", () => {
    const match = {
      lineupId: "lineup",
      title: "Window",
      hit: true,
      distance: 20,
      otherLevel: false,
    };
    const { plan } = roundToStrat(
      round([player(1, [[0, 0]])], {
        throws: [
          { ...thrown(1, 1), match },
          { ...thrown(1, 2), match: { ...match, hit: false, distance: 400 } },
          thrown(1, 3),
        ],
      }),
      "t",
      [],
    );

    const [hit, missed, unknown] = plan.phases[0].throws;
    expect(hit).toMatchObject({ lineupId: "lineup", lineupTitle: "Window" });
    expect(missed).not.toHaveProperty("lineupId");
    expect(unknown).not.toHaveProperty("lineupId");
  });

  it("names the players and throws that do not fit", () => {
    const { plan, omissions } = roundToStrat(
      round(
        [1, 2, 3, 4, 5, 6].map((id) => player(id, [[0, 0]])),
        { throws: Array.from({ length: 12 }, () => thrown(2, 1)) },
      ),
      "t",
      [],
    );

    expect(plan.players).toHaveLength(5);
    expect(plan.phases[0].throws).toHaveLength(10);
    expect(omissions).toEqual([
      "name 6 is left out, because a strat has at most 5 players.",
      "2 grenades of Player 2 in phase 1 are left out, because a player can throw at most 10.",
    ]);
  });

  it("follows the bomb until it is planted", () => {
    const details = round(
      [
        player(1, [[0, 0]], {
          carried: [
            { from: 0, to: 10 },
            { from: 12, to: 14 },
          ],
        }),
        player(2, [[0, 0]], { carried: [{ from: 10, to: 12 }] }),
        player(3, [[0, 0]], { carried: [{ from: 25, to: 31.5 }] }),
      ],
      {
        round: { number: 3, duration: 60, planted: 31.5 },
        plantedAt: at(7.7, 8),
      },
    );
    const bombs = (side: "t" | "ct") =>
      roundToStrat(details, side, [20, 32]).plan.phases.map((p) => p.bomb);

    expect(bombs("t")).toEqual([
      { carrier: 1 },
      { carrier: 3, planted: at(8, 8) },
      { planted: at(8, 8) },
    ]);
    expect(bombs("ct")).toEqual([
      {},
      { planted: at(8, 8) },
      { planted: at(8, 8) },
    ]);
  });
});
