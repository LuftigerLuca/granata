import { readFileSync } from "node:fs";
import path from "node:path";
import { gunzipSync } from "node:zlib";
import { expect, test } from "@playwright/test";
import type { DemoThrow } from "../src/lib/demos/throws";
import {
  createInvitationCode,
  createLineup,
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
  expect((await other.get(`/api/demos/${id}/rounds`)).status()).toBe(404);
  expect((await other.get(`/api/demos/${id}/rounds/1`)).status()).toBe(404);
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

test("throws that are in the library are recognized", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/demos");
  const picker = page.getByLabel("Upload a demo");
  await expect(picker).toBeEnabled();
  await picker.setInputFiles(demoFile("match.dem", inferno));
  const open = page.getByRole("link", { name: "Pick lineups from match.dem" });
  await expect(open).toBeVisible({ timeout: 20_000 });

  // Lineups that are newer than the demo: the smoke as it was thrown, and the molotov with a
  // target 500 units away. Own ones come first, so lineups of other tests do not matter.
  const [{ id }] = await (await page.request.get("/api/demos")).json();
  const throws: DemoThrow[] = await (
    await page.request.get(`/api/demos/${id}/throws`)
  ).json();
  const create = (type: string, title: string, shift: number) => {
    const {
      throw: from,
      target,
      ...found
    } = throws.find((t) => t.grenadeType === type)!;
    return createLineup(page, {
      map: "inferno",
      title,
      grenadeType: type,
      side: found.side,
      technique: found.technique,
      strength: found.strength,
      throwLayer: found.throwLayer,
      targetLayer: found.targetLayer,
      throw: from,
      target: { x: target.x + shift, y: target.y },
      pitch: found.pitch,
      yaw: found.yaw,
    });
  };
  await create("smoke", "Known smoke", 0);
  await create("molotov", "Known molotov", 500);

  await open.click();
  await expect(
    page.getByText("2 of 3 throws are known lineups, 1 of them missed."),
  ).toBeVisible();
  const list = page.getByRole("region", { name: "Throws" });
  await expect(list.getByText(/^Known, on target: Known smoke/)).toBeVisible();
  await expect(
    list.getByText("landed 500 units from the target"),
  ).toBeVisible();
  await expect(list.getByText("Not in the library")).toBeVisible();
  if (process.env.SHOTS) {
    await page.screenshot({
      path: `${process.env.SHOTS}/demo.png`,
      fullPage: true,
    });
  }

  const library = page.getByRole("group", { name: "Library" });
  const boxes = page.getByRole("checkbox");
  await library.getByRole("button", { name: "Known, missed" }).click();
  await expect(boxes).toHaveCount(1);
  await page.getByLabel("Round", { exact: true }).selectOption("Round 1");
  await expect(page.getByText("No throws match the filters.")).toBeVisible();
  await library.getByRole("button", { name: "Known, missed" }).click();
  await expect(boxes).toHaveCount(1);

  await page.getByRole("checkbox", { name: "Smoke" }).click();
  await page.getByRole("button", { name: "Continue with 1 picked" }).click();
  const note = page.getByRole("note");
  await expect(note).toContainText("probably in the library");
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/review.png` });
  }
  const opened = page.waitForEvent("popup");
  await note.getByRole("link", { name: "Known smoke" }).click();
  await expect(
    (await opened).getByRole("heading", { name: "Known smoke" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Create 1 lineup" }).click();
  await expect(page).toHaveURL(/\/maps\/inferno$/);
});

test("a round of a demo becomes a strat", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/demos");
  const picker = page.getByLabel("Upload a demo");
  await expect(picker).toBeEnabled();
  await picker.setInputFiles(demoFile("match.dem", inferno));
  await page
    .getByRole("link", { name: "Pick lineups from match.dem" })
    .click({ timeout: 20_000 });
  await page.getByRole("link", { name: "Make a strat from a round" }).click();

  // The demo has one whole round: 55 seconds with a plant after 30.
  await expect(page.getByRole("combobox", { name: "Round" })).toHaveValue("1");
  const phases = page.getByRole("list", { name: "Phases" });
  await expect(phases.getByRole("button")).toHaveText([
    "1. 0:00–0:20",
    "2. 0:20–0:31",
    "3. 0:31–0:40",
    "4. 0:40–0:55",
  ]);
  const bomb = page.getByRole("button", { name: "The bomb is planted here" });
  await expect(
    page.getByRole("button", { name: /^Player 1/ }).first(),
  ).toBeVisible();
  await expect(bomb).toHaveCount(0);
  await phases.getByRole("button", { name: "2. 0:20–0:31" }).click();
  await expect(bomb).toBeVisible();

  // The other side of the same round
  await page.getByRole("combobox", { name: "Side" }).selectOption("CT");
  await expect(page).toHaveURL(/\?round=1&side=ct$/);
  await expect(page.getByLabel("Name", { exact: true })).toHaveValue(
    "Inferno CT, round 1",
  );
  await page.getByRole("combobox", { name: "Side" }).selectOption("T");
  await expect(page.getByLabel("Name", { exact: true })).toHaveValue(
    "Inferno T, round 1",
  );

  await page
    .getByRole("button", { name: "Join phase 3 with the next one" })
    .click();
  await page.getByLabel("End of phase 1 in seconds").fill("15");
  await expect(phases.getByRole("button")).toHaveText([
    "1. 0:00–0:15",
    "2. 0:15–0:31",
    "3. 0:31–0:55",
  ]);
  await page.getByLabel("Name", { exact: true }).fill("Banana from a demo");
  await page.getByRole("button", { name: "Create strat" }).click();

  await expect(page).toHaveURL(/\/strats\/[0-9a-f-]+\/edit$/);
  await expect(page.getByRole("heading", { name: "Edit strat" })).toBeVisible();
  const strat = page.url().replace(/\/edit$/, "");

  // It stays when the demo is gone.
  await page.goto("/demos");
  await page.getByRole("button", { name: "Delete match.dem" }).click();
  await expect(page.getByText("You have no demos yet.")).toBeVisible();
  await page.goto(strat);
  await expect(
    page.getByRole("heading", { name: "Banana from a demo" }),
  ).toBeVisible();
  await expect(phases.getByRole("button")).toHaveCount(3);
  await phases.getByRole("button", { name: "2. 0:15–0:31" }).click();
  await expect(bomb).toBeVisible();
  await expect(page.getByText("has the bomb")).toBeVisible();
});
