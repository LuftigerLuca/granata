import { z } from "zod";
import type { components } from "@/lib/api/schema";
import { characters } from "@/lib/lineups/schema";

export type Team = components["schemas"]["Team"];
export type TeamMember = components["schemas"]["TeamMember"];
export type TeamRole = components["schemas"]["TeamRole"];

export const TEAM_ROLES: Record<TeamRole, string> = {
  owner: "Owner",
  editor: "Can edit",
  viewer: "Can view",
};

/** The roles that the owner can give; a team has only one owner. */
export const MEMBER_ROLES = {
  editor: TEAM_ROLES.editor,
  viewer: TEAM_ROLES.viewer,
};

// The same rules as the backend (internal/teams); the backend stays the authority.
export const teamSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Enter a name.")
    .refine((t) => characters(t) <= 120, "Use at most 120 characters."),
});

export const memberSchema = z.object({
  username: z.string().trim().min(1, "Enter a username."),
  role: z.enum(["editor", "viewer"]),
});

export type TeamValues = z.infer<typeof teamSchema>;
export type MemberValues = z.infer<typeof memberSchema>;
