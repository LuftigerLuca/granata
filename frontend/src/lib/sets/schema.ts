import { z } from "zod";
import type { components } from "@/lib/api/schema";
import { characters } from "@/lib/lineups/schema";

export type LineupSet = components["schemas"]["LineupSet"];

// The same rules as the backend (internal/lineups); the backend stays the authority.
export const MAX_SET_LINEUPS = 100;

export const setSchema = z.object({
  map: z.string().min(1, "Choose a map."),
  name: z
    .string()
    .trim()
    .min(1, "Enter a name.")
    .refine((t) => characters(t) <= 120, "Use at most 120 characters."),
  description: z
    .string()
    .refine((t) => characters(t) <= 4000, "Use at most 4000 characters."),
});

export type SetValues = z.infer<typeof setSchema>;
