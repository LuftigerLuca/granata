import { z } from "zod";
import type { components } from "@/lib/api/schema";
import { valuesOf, SIDES } from "@/lib/lineups/options";
import { setSchema } from "@/lib/sets/schema";

type Schemas = components["schemas"];
export type Strat = Schemas["Strat"];
export type StratPlan = Schemas["StratPlan"];
export type StratPhase = Schemas["StratPhase"];
export type StratPlayer = Schemas["StratPlayer"];
export type StratMove = Schemas["StratMove"];
export type StratThrow = Schemas["StratThrow"];
export type StratPoint = Schemas["StratPoint"];
export type LiveSession = Schemas["LiveSession"];

/** What the owner of a strat can change. */
export interface StratDraft {
  name: string;
  description: string;
  plan: StratPlan;
}

// The same limits as the backend (internal/stratplan); the backend stays the authority.
export const MAX_PLAYERS = 5;
export const MAX_PHASES = 20;
export const MAX_PATH_POINTS = 100;
export const MAX_THROWS = 10;
export const MAX_ENEMIES = 10;
export const MAX_LENGTH = {
  name: 120,
  description: 4000,
  playerName: 40,
  phaseName: 60,
  phaseNote: 1000,
  moveNote: 300,
  enemyText: 100,
};

// A strat has the same rules for its map and its texts as a set.
export const newStratSchema = setSchema.extend({
  side: z.enum(valuesOf(SIDES), "Choose a side."),
});

export type NewStratValues = z.input<typeof newStratSchema>;
