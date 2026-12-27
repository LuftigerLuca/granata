import { z } from "zod";

// The same rules as the backend (internal/auth); the backend stays the authority.
const username = z
  .string()
  .trim()
  .toLowerCase()
  .regex(
    /^[a-z0-9_]{3,32}$/,
    "Use 3 to 32 characters: letters, digits and underscore.",
  );

const password = z
  .string()
  .min(12, "Use at least 12 characters.")
  .max(128, "Use at most 128 characters.");

export const loginSchema = z.object({
  username,
  password: z.string().min(1, "Enter your password."),
});

export const registerSchema = z.object({
  username,
  password,
  invitationCode: z.string().trim().min(1, "Enter your invitation code."),
});

export const resetPasswordSchema = z.object({ password });

export type LoginValues = z.infer<typeof loginSchema>;
export type RegisterValues = z.infer<typeof registerSchema>;
export type ResetPasswordValues = z.infer<typeof resetPasswordSchema>;
