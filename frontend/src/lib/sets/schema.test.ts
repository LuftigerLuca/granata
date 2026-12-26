import { describe, expect, it } from "vitest";
import { setSchema } from "./schema";

describe("setSchema", () => {
  it("trims the name", () => {
    expect(
      setSchema.parse({ map: "mirage", name: " A execute ", description: "" }),
    ).toEqual({
      map: "mirage",
      name: "A execute",
      description: "",
    });
  });

  it.each([
    ["a missing map", { map: "", name: "A", description: "" }],
    ["a blank name", { map: "mirage", name: "  ", description: "" }],
    [
      "a name that is too long",
      { map: "mirage", name: "😀".repeat(121), description: "" },
    ],
    [
      "a description that is too long",
      { map: "mirage", name: "A", description: "x".repeat(4001) },
    ],
  ])("refuses %s", (_, values) => {
    expect(setSchema.safeParse(values).success).toBe(false);
  });

  it("counts an emoji as one character", () => {
    expect(
      setSchema.safeParse({
        map: "mirage",
        name: "😀".repeat(120),
        description: "",
      }).success,
    ).toBe(true);
  });
});
