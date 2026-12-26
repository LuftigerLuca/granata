import { describe, expect, it } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";
import { groupLandings, LANDING_RADIUS } from "./landings";

const lineup = (id: string, x: number, extra: Partial<Lineup> = {}) =>
  ({
    id,
    grenadeType: "smoke",
    targetLayer: "default",
    target: { x, y: 10 },
    ...extra,
  }) as Lineup;
const ids = (lineups: Lineup[]) =>
  groupLandings(lineups).map((landing) => landing.lineups.map((l) => l.id));

describe("groupLandings", () => {
  it("puts lineups that land close together into the middle of one spot", () => {
    const [a, b] = [lineup("a", 0), lineup("b", LANDING_RADIUS)];

    expect(groupLandings([a, b])).toEqual([
      {
        id: "a",
        type: "smoke",
        layer: "default",
        position: { x: LANDING_RADIUS / 2, y: 10 },
        lineups: [a, b],
      },
    ]);
  });

  it("keeps what is too far away, another type or on another level apart", () => {
    expect(
      ids([
        lineup("a", 0),
        lineup("far", LANDING_RADIUS + 1),
        lineup("type", 0, { grenadeType: "flash" }),
        lineup("level", 0, { targetLayer: "lower" }),
      ]),
    ).toEqual([["a"], ["far"], ["type"], ["level"]]);
  });

  it("measures from the first lineup, so a chain does not become one spot", () => {
    expect(ids([lineup("a", 0), lineup("b", 100), lineup("c", 200)])).toEqual([
      ["a", "b"],
      ["c"],
    ]);
  });

  it("has nothing to group without lineups", () => {
    expect(groupLandings([])).toEqual([]);
  });
});
