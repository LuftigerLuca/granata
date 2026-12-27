import { describe, expect, it } from "vitest";
import {
  emptyLineup,
  lineupSchema,
  toFormValues,
  toLineupInput,
  toPoint,
  type Lineup,
  type LineupFormValues,
} from "./schema";

const valid: LineupFormValues = {
  ...emptyLineup("default"),
  title: " Window smoke ",
  throw: { x: "1.5", y: "-2", z: "", layer: "default" },
  target: { x: "4", y: " 5 ", z: "-600", layer: "lower" },
  pitch: "-12.5",
  yaw: "90",
  tags: "Retake, b-site,, retake ",
};

const stored: Lineup = {
  id: "1",
  map: "nuke",
  throwLayer: "default",
  targetLayer: "lower",
  title: "Vent smoke",
  description: "Jump throw.",
  grenadeType: "smoke",
  side: "ct",
  technique: "run_jump",
  strength: "both_clicks",
  throw: { x: 1.5, y: -2 },
  target: { x: 4, y: 5, z: -600 },
  pitch: -12.5,
  yaw: 90,
  tags: ["b-site", "retake"],
  media: [],
  editable: true,
  createdAt: "2026-12-25T00:00:00Z",
  updatedAt: "2026-12-25T00:00:00Z",
};

/** The error messages by the path of their field. */
function errorsOf(change: Partial<LineupFormValues>) {
  const result = lineupSchema.safeParse({ ...valid, ...change });
  return Object.fromEntries(
    (result.error?.issues ?? []).map((i) => [i.path.join("."), i.message]),
  );
}

describe("lineupSchema", () => {
  it("turns the text of the form into the input of the API", () => {
    expect(toLineupInput("nuke", lineupSchema.parse(valid))).toEqual({
      map: "nuke",
      throwLayer: "default",
      targetLayer: "lower",
      title: "Window smoke",
      description: "",
      grenadeType: "smoke",
      side: "t",
      technique: "standing",
      strength: "left_click",
      throw: { x: 1.5, y: -2, z: undefined },
      target: { x: 4, y: 5, z: -600 },
      pitch: -12.5,
      yaw: 90,
      tags: ["retake", "b-site"],
    });
  });

  it("names everything that is missing in an empty form", () => {
    expect(Object.keys(errorsOf(emptyLineup("default"))).sort()).toEqual([
      "pitch",
      "target.x",
      "target.y",
      "throw.x",
      "throw.y",
      "title",
      "yaw",
    ]);
  });

  it.each([
    ["title", { title: "  " }, "Enter a title."],
    ["title", { title: "a".repeat(121) }, "at most 120"],
    ["description", { description: "a".repeat(4001) }, "at most 4000"],
    ["pitch", { pitch: "90.1" }, "between -90 and 90"],
    ["pitch", { pitch: "1e1" }, "between -90 and 90"],
    ["yaw", { yaw: "-180.1" }, "between -180 and 180"],
    ["yaw", { yaw: "12,5" }, "between -180 and 180"],
    ["tags", { tags: "a$" }, "A tag has"],
    ["tags", { tags: "a".repeat(33) }, "A tag has"],
    ["tags", { tags: "1,2,3,4,5,6,7,8,9,10,11" }, "at most 10 tags"],
    ["throw.x", { throw: { ...valid.throw, x: "100001" } }, "Click the map"],
    ["target.z", { target: { ...valid.target, z: "high" } }, "altitude"],
  ])("rejects a bad %s: %j", (path, change, message) => {
    expect(errorsOf(change)).toEqual({
      [path]: expect.stringContaining(message),
    });
  });

  it("accepts the limits and counts an emoji as one character", () => {
    expect(
      errorsOf({
        title: "💣".repeat(120),
        description: "a".repeat(4000),
        pitch: "-90",
        yaw: "180",
        throw: { x: "100000", y: "-100000", z: "0", layer: "default" },
        tags: `${"a".repeat(32)},2,3,4,5,6,7,8,9,10`,
      }),
    ).toEqual({});
  });
});

describe("toFormValues", () => {
  it("survives the way through the form unchanged", () => {
    const values = toFormValues(stored);

    expect(values.throw).toEqual({
      x: "1.5",
      y: "-2",
      z: "",
      layer: "default",
    });
    expect(values.tags).toBe("b-site, retake");
    expect(stored).toMatchObject(
      JSON.parse(
        JSON.stringify(toLineupInput("nuke", lineupSchema.parse(values))),
      ),
    );
  });
});

describe("toPoint", () => {
  it("needs two valid numbers", () => {
    expect(toPoint({ x: " 1.5", y: "-2 " })).toEqual({ x: 1.5, y: -2 });
    expect(toPoint({ x: "", y: "-2" })).toBeNull();
    expect(toPoint({ x: "1", y: "-" })).toBeNull();
  });
});
