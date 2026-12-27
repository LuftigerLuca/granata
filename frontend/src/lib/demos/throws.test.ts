import { describe, expect, it } from "vitest";
import { lineupSchema, toLineupInput } from "@/lib/lineups/schema";
import {
  filterThrows,
  isMoving,
  NO_THROW_FILTERS,
  statusOf,
  summarize,
  throwToFormValues,
  type DemoThrow,
} from "./throws";

const smoke: DemoThrow = {
  id: "1",
  round: 3,
  player: "ropz",
  grenadeType: "smoke",
  side: "ct",
  technique: "jump",
  strength: "both_clicks",
  throwLayer: "default",
  targetLayer: "lower",
  throw: { x: 618.4292602, y: -0.0000001, z: 136.0312 },
  target: { x: 4, y: 5 },
  pitch: -3.2869720458,
  yaw: 70.0817,
};
const match = {
  lineupId: "l",
  title: "Window",
  hit: true,
  distance: 10,
  otherLevel: false,
};
const flash: DemoThrow = {
  ...smoke,
  id: "2",
  round: 4,
  grenadeType: "flash",
  match,
};
const other: DemoThrow = {
  ...smoke,
  id: "3",
  player: "s1mple",
  match: { ...match, hit: false },
};

describe("filterThrows", () => {
  it.each([
    [{}, ["1", "2", "3"]],
    [{ player: "ropz" }, ["1", "2"]],
    [{ round: 3 }, ["1", "3"]],
    [{ types: ["flash" as const, "he" as const] }, ["2"]],
    [{ player: "s1mple", round: 4 }, []],
    [{ statuses: ["hit" as const] }, ["2"]],
    [{ statuses: ["missed" as const, "unknown" as const] }, ["1", "3"]],
    [{ statuses: ["unknown" as const], player: "s1mple" }, []],
  ])("with %j", (filters, ids) => {
    const found = filterThrows([smoke, flash, other], {
      ...NO_THROW_FILTERS,
      ...filters,
    });
    expect(found.map((t) => t.id)).toEqual(ids);
  });
});

it("every throw has one status", () => {
  expect([smoke, flash, other].map(statusOf)).toEqual([
    "unknown",
    "hit",
    "missed",
  ]);
  expect(summarize([smoke, flash, other])).toBe(
    "2 of 3 throws are known lineups, 1 of them missed.",
  );
  expect(summarize([smoke])).toBe("0 of 1 throws are known lineups.");
});

it.each([
  ["standing", false],
  ["crouch", false],
  ["jump", false],
  ["walk", true],
  ["run", true],
  ["run_jump", true],
] as const)("a player with the technique %s moves: %s", (technique, moving) => {
  expect(isMoving({ ...smoke, technique })).toBe(moving);
});

it("a throw becomes a valid lineup", () => {
  const values = lineupSchema.parse(throwToFormValues(smoke));

  expect(toLineupInput("nuke", values)).toEqual({
    map: "nuke",
    title: "Smoke by ropz, round 3",
    description: "",
    grenadeType: "smoke",
    side: "ct",
    technique: "jump",
    strength: "both_clicks",
    throwLayer: "default",
    targetLayer: "lower",
    throw: { x: 618.429, y: 0, z: 136.031 },
    target: { x: 4, y: 5, z: undefined },
    pitch: -3.287,
    yaw: 70.082,
    tags: [],
  });
});
