import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

const position = { x: 1, y: 2 };
const lineup = {
  map: "mirage",
  throwLayer: "default",
  targetLayer: "default",
  title: "Window smoke",
  grenadeType: "smoke",
  side: "t",
  technique: "jump",
  strength: "left_click",
  throw: position,
  target: position,
  pitch: 0,
  yaw: 0,
};

test("the console commands of a lineup can be copied", async ({
  page,
  context,
}) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/lineups", { data: lineup });
  const { id } = await created.json();
  await page.goto(`/lineups/${id}/edit`);
  const commands = page.getByRole("region", { name: "Console commands" });
  await expect(
    commands.getByRole("textbox", { name: "Load the map" }),
  ).toHaveValue("map de_mirage; sv_cheats 1");
  await expect(commands.getByText("needs its altitude")).toBeVisible();

  // The altitude makes the second command possible.
  await page.request.put(`/api/lineups/${id}`, {
    data: { ...lineup, throw: { x: -670.5, y: -847, z: -167.97 }, yaw: 120 },
  });
  await page.reload();
  const copy = commands.getByRole("button", {
    name: "Copy: Go to the throw position",
  });
  await copy.focus();
  await page.keyboard.press("Enter");
  await expect(commands.getByText("The command is copied.")).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    "setpos -670.5 -847 -167.97; setang 0 120",
  );
  await expect(page).toHaveURL(/\/edit$/);
});

test("the commands for practicing are next to the lineup, but not on a shared page", async ({
  page,
  context,
}) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.setViewportSize({ width: 375, height: 700 });
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/lineups", {
    data: { ...lineup, throw: { x: -670.5, y: -847, z: -167.97 }, yaw: 120 },
  });
  const { id } = await created.json();
  await page.goto(`/lineups/${id}`);
  const trigger = page.getByRole("button", { name: "Practice in CS2" });
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await trigger.focus();
  await page.keyboard.press("Enter");
  await expect(trigger).toHaveAttribute("aria-expanded", "true");

  const copy = page.getByRole("button", {
    name: "Copy: Go to the throw position and aim yourself",
  });
  await copy.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByText("The command is copied.")).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
    "setpos -670.5 -847 -167.97",
  );
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);

  const shared = await page.request.put(`/api/lineups/${id}/share`);
  const { token } = await shared.json();
  await page.goto(`/shared/lineups/${token}`);
  await expect(
    page.getByRole("heading", { name: "Window smoke" }),
  ).toBeVisible();
  await expect(trigger).toHaveCount(0);
});

test("the owner adds and deletes a screenshot, nobody else can see it", async ({
  page,
  playwright,
  baseURL,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  // A real picture with an aspect ratio of 4:3: the radar in the browser.
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto("/maps/mirage");
  await expect(page.getByRole("application")).toBeVisible();
  const picture = await page.screenshot();

  const created = await page.request.post("/api/lineups", { data: lineup });
  const { id } = await created.json();
  await page.goto(`/lineups/${id}/edit`);
  const picker = page.getByLabel("Add a screenshot");
  await expect(picker).toBeEnabled();

  await picker.setInputFiles({
    name: "broken.png",
    mimeType: "image/png",
    buffer: picture.subarray(0, 2000),
  });
  await expect(page.getByText("the image is damaged")).toBeVisible();

  await picker.setInputFiles({
    name: "shot.png",
    mimeType: "image/png",
    buffer: picture,
  });
  const shot = page.getByRole("img", { name: "Screenshot 1" });
  await expect(shot).toBeVisible({ timeout: 15_000 });
  await expect
    .poll(() =>
      shot.evaluate((img: HTMLImageElement) => [
        img.naturalWidth,
        img.naturalHeight,
      ]),
    )
    .toEqual([1920, 1080]);

  // It is stored, as WebP, and only for users who are logged in.
  await page.reload();
  await expect(shot).toBeVisible();
  const url = (await shot.getAttribute("src"))!;
  const image = await page.request.get(url);
  expect(image.headers()["content-type"]).toBe("image/webp");
  const other = await playwright.request.newContext({ baseURL });
  expect((await other.get(url)).status()).toBe(401);
  await registerViaApi(other);
  expect((await other.get(url)).status()).toBe(200);
  expect((await other.delete(url)).status()).toBe(404);
  await other.dispose();

  await page.getByRole("button", { name: "Delete screenshot 1" }).click();
  await expect(shot).toHaveCount(0);
  expect((await page.request.get(url)).status()).toBe(404);
});
