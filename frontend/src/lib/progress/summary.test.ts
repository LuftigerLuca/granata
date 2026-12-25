import { describe, expect, it } from "vitest";
import { sumCounts } from "./summary";

describe("sumCounts", () => {
  it("adds up every count, and does not count due lineups twice", () => {
    expect(
      sumCounts([
        { new: 1, learning: 2, known: 3, due: 2 },
        { new: 10, learning: 0, known: 5, due: 1 },
      ]),
    ).toEqual({ new: 11, learning: 2, known: 8, due: 3, total: 21 });
  });

  it("is zero without counts", () => {
    expect(sumCounts([])).toEqual({
      new: 0,
      learning: 0,
      known: 0,
      due: 0,
      total: 0,
    });
  });
});
