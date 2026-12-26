import { expect, test } from "@playwright/test";
import { createInvitationCode, register, uniqueUsername } from "./support";

test("a lineup is shown with its throw, and with a screenshot once it has one", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/lineups", {
    data: {
      map: "nuke",
      throwLayer: "lower",
      targetLayer: "default",
      title: "Vent smoke",
      description: "Aim at the pipe.",
      grenadeType: "smoke",
      side: "t",
      technique: "jump",
      strength: "left_click",
      throw: { x: 500, y: -900 },
      target: { x: 900, y: -300, z: -400 },
      pitch: -12.5,
      yaw: 90,
      tags: ["retake"],
    },
  });
  expect(created.status()).toBe(201);
  const { id } = await created.json();

  await page.goto("/maps/nuke?mine=1");
  await page.getByRole("link", { name: "Vent smoke" }).click();

  await expect(page.getByRole("heading", { name: "Vent smoke" })).toBeVisible();
  await expect(page.getByText("Jump throw", { exact: true })).toBeVisible();
  await expect(page.getByText("-12.5°")).toBeVisible();
  await expect(page.getByText("500, -900 (Lower)")).toBeVisible();
  await expect(page.getByText("Aim at the pipe.")).toBeVisible();
  const svg = page.getByRole("main").getByRole("application");
  await expect(svg.locator("image")).toHaveAttribute(
    "href",
    "/radar/nuke_lower.png",
  );
  await expect(svg.locator("line")).toHaveCount(1);
  await expect(page.getByText("There are no screenshots yet.")).toBeVisible();

  const uploaded = await page.request.post(`/api/lineups/${id}/media`, {
    headers: { "Content-Type": "image/png" },
    data: await page.screenshot(),
  });
  expect(uploaded.status()).toBe(201);
  await page.reload();

  const shot = page.getByRole("img", { name: /^Screenshot 1/ });
  await shot.scrollIntoViewIfNeeded();
  await expect
    .poll(() => shot.evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBe(1920);
});

test("an upload on the edit page shows up on the page of the lineup", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const position = { x: 0, y: 0 };
  const created = await page.request.post("/api/lineups", {
    data: {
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
    },
  });
  const { id } = await created.json();

  // Visited first, so that Next.js could show an outdated copy afterwards.
  await page.goto(`/lineups/${id}`);
  await expect(page.getByText("There are no screenshots yet.")).toBeVisible();
  await page.getByRole("link", { name: "Edit" }).click();
  const picker = page.getByLabel("Add a screenshot");
  await expect(picker).toBeEnabled();
  await picker.setInputFiles({
    name: "shot.png",
    mimeType: "image/png",
    buffer: await page.screenshot(),
  });
  await expect(
    page.getByRole("button", { name: "Delete screenshot 1" }),
  ).toBeVisible({ timeout: 15_000 });
  await page.getByRole("link", { name: "Back to the lineup" }).click();

  await expect(page.getByRole("img", { name: /full size$/ })).toBeVisible();
});
