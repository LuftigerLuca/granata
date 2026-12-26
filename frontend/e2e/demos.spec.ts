import { readFileSync } from "node:fs";
import path from "node:path";
import { gunzipSync } from "node:zlib";
import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  formError,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

/** The start of a real demo with three throws on Inferno, see testdata/demos. */
const inferno = gunzipSync(
  readFileSync(
    path.resolve(import.meta.dirname, "../../testdata/demos/inferno.dem.gz"),
  ),
);

/**
 * A frame with an unknown command (60), which is skipped. It makes the demo larger than
 * the 10 MB that Next.js lets through in one request. The size is a varint.
 */
const PADDING = 14_000_000;
const padding = Buffer.concat([
  Buffer.from([
    60,
    0,
    (PADDING & 127) | 128,
    ((PADDING >> 7) & 127) | 128,
    ((PADDING >> 14) & 127) | 128,
    PADDING >> 21,
  ]),
  Buffer.alloc(PADDING),
]);
/** Magic bytes and two offsets are in front of the first frame. */
const HEADER = 16;
const demo = Buffer.concat([
  inferno.subarray(0, HEADER),
  padding,
  inferno.subarray(HEADER),
]);
const demoFile = (name: string, buffer: Buffer) => ({
  name,
  mimeType: "application/octet-stream",
  buffer,
});

test("a demo is uploaded in parts and its throws are found", async ({
  page,
  playwright,
  baseURL,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.getByRole("link", { name: "Demos", exact: true }).click();
  const picker = page.getByLabel("Upload a demo");
  await expect(picker).toBeEnabled();
  const row = (name: string) =>
    page.getByRole("listitem").filter({ hasText: name });

  await picker.setInputFiles(demoFile("match.dem", demo));
  await expect(row("match.dem").getByText("Inferno: 3 throws")).toBeVisible({
    timeout: 20_000,
  });

  await picker.setInputFiles(
    demoFile("cut-off.dem", inferno.subarray(0, 1_000_000)),
  );
  await expect(row("cut-off.dem").getByText("ends too early")).toBeVisible({
    timeout: 20_000,
  });

  await picker.setInputFiles(demoFile("notes.dem", Buffer.alloc(100, "x")));
  await expect(formError(page, "not a CS2 demo")).toBeVisible();
  await expect(row("notes.dem")).toHaveCount(0);

  // The demos are stored, and only for the owner.
  await page.reload();
  await expect(row("match.dem").getByText("Inferno: 3 throws")).toBeVisible();
  const [{ id }] = await (await page.request.get("/api/demos")).json();
  const other = await playwright.request.newContext({ baseURL });
  expect((await other.get(`/api/demos/${id}`)).status()).toBe(401);
  await registerViaApi(other);
  expect((await other.get(`/api/demos/${id}`)).status()).toBe(404);
  expect((await other.get(`/api/demos/${id}/throws`)).status()).toBe(404);
  await other.dispose();

  await page.getByRole("button", { name: "Delete match.dem" }).click();
  await expect(row("match.dem")).toHaveCount(0);
});

test("throws of a demo become lineups", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/demos");
  const picker = page.getByLabel("Upload a demo");
  await expect(picker).toBeEnabled();
  await picker.setInputFiles(demoFile("match.dem", inferno));
  await page
    .getByRole("link", { name: "Pick lineups from match.dem" })
    .click({ timeout: 20_000 });

  await expect(page.getByText("3 of 3 throws")).toBeVisible();
  await page.getByLabel("Round", { exact: true }).selectOption("Round 2");
  await expect(page.getByRole("checkbox")).toHaveCount(2);
  await page.getByRole("checkbox", { name: "Molotov" }).click();
  await page.getByLabel("Round", { exact: true }).selectOption("All rounds");
  // The smoke on the map, with a marker at both ends
  await expect(
    page.getByRole("button", {
      name: /^Throw position of Round 1, .*: Smoke$/,
    }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: /^Landing position of Round 1, .*: Smoke$/ })
    .click();
  await page.getByRole("button", { name: "Continue with 2 picked" }).click();

  const smoke = page.getByRole("group", { name: /: Smoke$/ });
  await expect(smoke.getByLabel("Title")).toHaveValue(/^Smoke by .+, round 1$/);
  await expect(smoke.getByLabel("Technique")).toHaveValue("walk");
  await smoke.getByLabel("Title").fill("Banana smoke");
  await smoke.getByLabel("Tags").fill("b-site");
  await page.getByRole("button", { name: "Create 2 lineups" }).click();

  await expect(page).toHaveURL(/\/maps\/inferno$/);
  await page.getByRole("button", { name: "Only mine" }).click();
  await expect(page).toHaveURL(/\?mine=1$/);
  const lineups = page.getByRole("region", { name: "Lineups" });
  await expect(lineups.getByRole("listitem")).toHaveCount(2);
  await expect(lineups.getByText(/^Molotov by .+, round 2$/)).toBeVisible();
  await lineups.getByRole("link", { name: "Banana smoke" }).click();
  await expect(page.getByText("618.429, 1953.589, 136.031")).toBeVisible();
  await expect(
    page.getByRole("definition").filter({ hasText: "Walking" }),
  ).toBeVisible();

  // Nothing is picked when the visitor comes back to the demo.
  await page.goBack();
  await page.goBack();
  await expect(page.getByText("3 of 3 throws")).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Continue with 0 picked" }),
  ).toBeDisabled();
});
