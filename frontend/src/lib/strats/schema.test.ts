import { describe, expect, it } from "vitest";
import { newStratSchema } from "./schema";

const values = { map: "nuke", side: "ct", name: " A ", description: "" };

describe("newStratSchema", () => {
  it("accepts a strat for a side of a map", () => {
    expect(newStratSchema.parse(values)).toEqual({ ...values, name: "A" });
  });

  it.each([
    ["map", ""],
    ["side", ""],
    ["name", " "],
  ])("needs a %s", (field, value) => {
    const result = newStratSchema.safeParse({ ...values, [field]: value });
    expect(result.error?.issues[0].path).toEqual([field]);
  });
});
