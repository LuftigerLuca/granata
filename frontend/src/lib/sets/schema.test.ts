import { describe, expect, it } from "vitest";
import { setSchema } from "./schema";

describe("setSchema", () => {
  it("trims the name", () => {
    expect(setSchema.parse({ name: " A execute ", description: "" })).toEqual({
      name: "A execute",
      description: "",
    });
  });

  it.each([
    ["a blank name", { name: "  ", description: "" }],
    ["a name that is too long", { name: "😀".repeat(121), description: "" }],
    [
      "a description that is too long",
      { name: "A", description: "x".repeat(4001) },
    ],
  ])("refuses %s", (_, values) => {
    expect(setSchema.safeParse(values).success).toBe(false);
  });

  it("counts an emoji as one character", () => {
    expect(
      setSchema.safeParse({ name: "😀".repeat(120), description: "" }).success,
    ).toBe(true);
  });
});
