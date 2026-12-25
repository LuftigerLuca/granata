import type { MapPosition } from "@/components/radar-map/radar-map";
import type { components } from "@/lib/api/schema";
import type { Lineup } from "@/lib/lineups/schema";

/**
 * The largest distance for a rating, in game units (1 unit is 1 inch). A fingertip on
 * a phone covers about 150 units of a radar that is not zoomed in.
 */
export const SPOT_ON_DISTANCE = 150;
export const CLOSE_DISTANCE = 400;

const METERS_PER_UNIT = 0.0254;

export const RATINGS = {
  spot_on: "Spot on",
  close: "Close",
  missed: "Missed",
} as const;
export type Rating = keyof typeof RATINGS;

/**
 * The review grade of a rating. Never "easy": the quiz asks for the position and not
 * for the technique, so it proves only a part of the lineup.
 */
export const GRADES: Record<Rating, components["schemas"]["ReviewGrade"]> = {
  spot_on: "good",
  close: "hard",
  missed: "again",
};

export interface Score {
  rating: Rating;
  /** The distance on the radar in meters. */
  meters: number;
  /** Whether the guess is on the level of the throw position. */
  sameLevel: boolean;
}

/** Rates a guess for the throw position of a lineup. Another level is always a miss. */
export function rateGuess(
  guess: MapPosition,
  lineup: Pick<Lineup, "throw" | "throwLayer">,
): Score {
  const distance = Math.hypot(
    guess.x - lineup.throw.x,
    guess.y - lineup.throw.y,
  );
  const sameLevel = guess.layer === lineup.throwLayer;
  let rating: Rating = "missed";
  if (sameLevel && distance <= SPOT_ON_DISTANCE) {
    rating = "spot_on";
  } else if (sameLevel && distance <= CLOSE_DISTANCE) {
    rating = "close";
  }
  return { rating, meters: distance * METERS_PER_UNIT, sameLevel };
}
