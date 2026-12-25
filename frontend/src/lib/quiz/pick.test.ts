import { describe, expect, it } from "vitest";
import { pickRandom } from "./pick";

describe("pickRandom", () => {
  it("picks with the given randomness and nothing twice", () => {
    const values = [0.99, 0, 0.5];

    expect(pickRandom(["a", "b", "c", "d"], 3, () => values.shift()!)).toEqual([
      "d",
      "a",
      "c",
    ]);
  });

  it("returns everything when there are fewer items, and leaves them alone", () => {
    const items = [1, 2, 3];

    expect(pickRandom(items, 10).sort()).toEqual([1, 2, 3]);
    expect(items).toEqual([1, 2, 3]);
    expect(pickRandom([], 10)).toEqual([]);
  });
});
