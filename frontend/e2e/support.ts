import { execFileSync } from "node:child_process";
import path from "node:path";
import { expect, type APIRequestContext, type Page } from "@playwright/test";

export const PASSWORD = "a perfectly fine password";

/** A username that cannot collide with earlier test runs. */
export function uniqueUsername() {
  return `user_${Math.random().toString(36).slice(2, 10)}`;
}

/** Runs a command in a container of the stack. */
function compose(service: string, ...command: string[]) {
  const repoRoot = path.resolve(import.meta.dirname, "..", "..");
  return execFileSync(
    "docker",
    ["compose", "exec", "-T", service, ...command],
    { cwd: repoRoot, encoding: "utf8" },
  ).trim();
}

/** Runs a command of the backend, like an operator. */
function server(...args: string[]) {
  return compose("backend", "server", ...args);
}

/** Changes the database directly, for what only time can do. Usernames are safe to put into the SQL. */
export function sql(statement: string) {
  compose(
    "db",
    "psql",
    "-U",
    "granata",
    "-v",
    "ON_ERROR_STOP=1",
    "-c",
    statement,
  );
}

/** Creates the first invitation the way an operator does it. */
export function createInvitationCode() {
  return server("invite");
}

/** Makes an account an admin the way an operator does it. */
export function makeAdmin(username: string) {
  server("admin", username);
}

export async function register(page: Page, username: string, code: string) {
  await page.goto("/register");
  await page.getByLabel("Invitation code").fill(code);
  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page.getByText(`Signed in as ${username}`)).toBeVisible();
}

/** The error message of a form. Next.js has its own, empty role="alert" announcer, so match by text. */
export function formError(page: Page, text: string) {
  return page.getByRole("alert").filter({ hasText: text });
}

/** Registers a new user through the API; the cookie stays in the request context. */
export async function registerViaApi(request: APIRequestContext) {
  const response = await request.post("/api/auth/register", {
    data: {
      username: uniqueUsername(),
      password: PASSWORD,
      invitationCode: createInvitationCode(),
    },
  });
  expect(response.ok()).toBe(true);
}

/** Stores a lineup of the user who is logged in on the page. */
export async function createLineup(page: Page, data: Record<string, unknown>) {
  const response = await page.request.post("/api/lineups", {
    data: {
      map: "mirage",
      throwLayer: "default",
      targetLayer: "default",
      grenadeType: "smoke",
      side: "t",
      technique: "jump",
      strength: "left_click",
      throw: { x: -670, y: -847 },
      target: { x: -1200, y: -600 },
      pitch: 0,
      yaw: 0,
      ...data,
    },
  });
  expect(response.status()).toBe(201);
}
