import { z } from "zod";
import type { components } from "@/lib/api/schema";
import {
  GRENADE_TYPES,
  SIDES,
  STRENGTHS,
  TECHNIQUES,
  valuesOf,
} from "./options";

export type Lineup = components["schemas"]["Lineup"];
type LineupInput = components["schemas"]["LineupInput"];

// The same rules as the backend (internal/lineups); the backend stays the authority.
const MAX_COORDINATE = 100_000;
export const MAX_TAGS = 10;
const NUMBER = /^-?\d+(\.\d+)?$/;
export const TAG = /^[a-z0-9]([a-z0-9 _-]{0,30}[a-z0-9])?$/;

/** Characters as the backend counts them: an emoji is one, not two. */
export const characters = (text: string) => [...text].length;

function inRange(text: string, limit: number) {
  return NUMBER.test(text) && Math.abs(Number(text)) <= limit;
}

/** A number typed into a text field, between -limit and limit. */
function numberField(limit: number, message: string) {
  return z
    .string()
    .trim()
    .refine((text) => inRange(text, limit), message)
    .transform(Number);
}

const coordinate = numberField(
  MAX_COORDINATE,
  "Click the map, or enter x and y as numbers between -100000 and 100000.",
);

const altitude = z
  .string()
  .trim()
  .refine(
    (text) => text === "" || inRange(text, MAX_COORDINATE),
    "Enter the altitude as a number between -100000 and 100000, or leave it empty.",
  )
  .transform((text) => (text === "" ? undefined : Number(text)));

const position = z.object({
  x: coordinate,
  y: coordinate,
  z: altitude,
  layer: z.string(),
});

const tags = z
  .string()
  .transform((text) => [
    ...new Set(
      text
        .split(",")
        .map((tag) => tag.trim().toLowerCase())
        .filter((tag) => tag !== ""),
    ),
  ])
  .refine(
    (list) => list.every((tag) => TAG.test(tag)),
    "A tag has 1 to 32 letters, digits, spaces, hyphens or underscores, and starts and ends with a letter or digit.",
  )
  .refine((list) => list.length <= MAX_TAGS, "Use at most 10 tags.");

export const lineupSchema = z.object({
  title: z
    .string()
    .trim()
    .min(1, "Enter a title.")
    .refine((t) => characters(t) <= 120, "Use at most 120 characters."),
  description: z
    .string()
    .refine((t) => characters(t) <= 4000, "Use at most 4000 characters."),
  grenadeType: z.enum(valuesOf(GRENADE_TYPES)),
  side: z.enum(valuesOf(SIDES)),
  technique: z.enum(valuesOf(TECHNIQUES)),
  strength: z.enum(valuesOf(STRENGTHS)),
  throw: position,
  target: position,
  pitch: numberField(90, "Enter a number between -90 and 90."),
  yaw: numberField(180, "Enter a number between -180 and 180."),
  tags,
});

/** What the fields of the form hold: numbers and tags are still text. */
export type LineupFormValues = z.input<typeof lineupSchema>;
export type LineupValues = z.output<typeof lineupSchema>;
export type PositionName = "throw" | "target";

/** The form of a new lineup; both positions start on the given layer. */
export function emptyLineup(layer: string): LineupFormValues {
  const nowhere = { x: "", y: "", z: "", layer };
  return {
    title: "",
    description: "",
    grenadeType: "smoke",
    side: "t",
    technique: "standing",
    strength: "left_click",
    throw: nowhere,
    target: nowhere,
    pitch: "",
    yaw: "",
    tags: "",
  };
}

/** The form of a stored lineup. */
export function toFormValues(lineup: Lineup): LineupFormValues {
  const toText = (
    { x, y, z }: Lineup["throw"],
    layer: string,
  ): LineupFormValues["throw"] => ({
    x: String(x),
    y: String(y),
    z: z === undefined ? "" : String(z),
    layer,
  });
  return {
    title: lineup.title,
    description: lineup.description,
    grenadeType: lineup.grenadeType,
    side: lineup.side,
    technique: lineup.technique,
    strength: lineup.strength,
    throw: toText(lineup.throw, lineup.throwLayer),
    target: toText(lineup.target, lineup.targetLayer),
    pitch: String(lineup.pitch),
    yaw: String(lineup.yaw),
    tags: lineup.tags.join(", "),
  };
}

/** The body for the API from the validated values of the form. */
export function toLineupInput(map: string, values: LineupValues): LineupInput {
  const {
    throw: { layer: throwLayer, ...throwPosition },
    target: { layer: targetLayer, ...targetPosition },
    ...rest
  } = values;
  return {
    ...rest,
    map,
    throwLayer,
    targetLayer,
    throw: throwPosition,
    target: targetPosition,
  };
}

/** The position as a point on the map, or null while x and y are not valid numbers. */
export function toPoint({ x, y }: { x: string; y: string }) {
  const [px, py] = [x.trim(), y.trim()];
  if (!inRange(px, MAX_COORDINATE) || !inRange(py, MAX_COORDINATE)) {
    return null;
  }
  return { x: Number(px), y: Number(py) };
}
