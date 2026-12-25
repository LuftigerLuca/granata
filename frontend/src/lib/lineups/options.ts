import type { components } from "@/lib/api/schema";

type Schemas = components["schemas"];
type Labels<T extends string> = Record<T, string>;

// Records and not arrays, so that a new value in the API contract is a type error here.
export const GRENADE_TYPES: Labels<Schemas["GrenadeType"]> = {
  smoke: "Smoke",
  flash: "Flash",
  molotov: "Molotov",
  he: "HE grenade",
};

export const SIDES: Labels<Schemas["TeamSide"]> = { t: "T", ct: "CT" };

export const TECHNIQUES: Labels<Schemas["ThrowTechnique"]> = {
  standing: "Standing",
  walk: "Walking",
  run: "Running",
  jump: "Jump throw",
  run_jump: "Running jump throw",
  crouch: "Crouching",
};

export const STRENGTHS: Labels<Schemas["ThrowStrength"]> = {
  left_click: "Left click (full)",
  right_click: "Right click (short)",
  both_clicks: "Both clicks (medium)",
};

export const LEARNING_STATUSES: Labels<Schemas["LearningStatus"]> = {
  new: "New",
  learning: "Learning",
  known: "Known",
};

export const REVIEW_GRADES: Labels<Schemas["ReviewGrade"]> = {
  again: "Again",
  hard: "Hard",
  good: "Good",
  easy: "Easy",
};

/** The values of a label record in display order, typed as its keys. */
export function valuesOf<T extends string>(labels: Labels<T>): T[] {
  return Object.keys(labels) as T[];
}
