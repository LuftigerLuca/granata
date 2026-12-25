import { describe, expect, it } from "vitest";
import { lineupSchema, toLineupInput } from "@/lib/lineups/schema";
import {
  filterThrows,
  NO_THROW_FILTERS,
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
const flash: DemoThrow = { ...smoke, id: "2", round: 4, grenadeType: "flash" };
const other: DemoThrow = { ...smoke, id: "3", player: "s1mple" };

describe("filterThrows", () => {
  it.each([
    [{}, ["1", "2", "3"]],
    [{ player: "ropz" }, ["1", "2"]],
    [{ round: 3 }, ["1", "3"]],
    [{ types: ["flash" as const, "he" as const] }, ["2"]],
    [{ player: "s1mple", round: 4 }, []],
  ])("with %j", (filters, ids) => {
    const found = filterThrows([smoke, flash, other], {
      ...NO_THROW_FILTERS,
      ...filters,
    });
    expect(found.map((t) => t.id)).toEqual(ids);
  });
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
