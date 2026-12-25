import { describe, expect, it } from "vitest";
import {
  CLOSE_DISTANCE,
  GRADES,
  rateGuess,
  SPOT_ON_DISTANCE,
  type Rating,
} from "./score";

const lineup = { throw: { x: 1000, y: -500, z: 64 }, throwLayer: "default" };

describe("rateGuess", () => {
  it.each<[string, number, Rating]>([
    ["the exact position", 0, "spot_on"],
    ["the last spot on distance", SPOT_ON_DISTANCE, "spot_on"],
    ["just outside of it", SPOT_ON_DISTANCE + 1, "close"],
    ["the last close distance", CLOSE_DISTANCE, "close"],
    ["just outside of that", CLOSE_DISTANCE + 1, "missed"],
    ["the other end of the map", 5000, "missed"],
  ])("rates %s", (_, distance, rating) => {
    for (const [x, y] of [
      [1000 + distance, -500],
      [1000, -500 - distance],
    ]) {
      const score = rateGuess({ x, y, layer: "default" }, lineup);
      expect(score.rating).toBe(rating);
      expect(score.sameLevel).toBe(true);
    }
  });

  it("measures the direct way, in meters", () => {
    const guess = { x: 1300, y: -100, layer: "default" };

    expect(rateGuess(guess, lineup).meters).toBeCloseTo(500 * 0.0254);
  });

  it("counts another level as a miss, however close it is", () => {
    const guess = { x: 1000, y: -500, layer: "lower" };

    expect(rateGuess(guess, lineup)).toEqual({
      rating: "missed",
      meters: 0,
      sameLevel: false,
    });
  });
});

describe("GRADES", () => {
  it("never says easy, because the quiz does not ask for the technique", () => {
    expect(GRADES).toEqual({ spot_on: "good", close: "hard", missed: "again" });
  });
});
