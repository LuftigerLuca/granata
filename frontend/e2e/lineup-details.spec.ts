import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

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

test("the screenshots open in a popup, also on a shared page on a phone", async ({
  page,
  context,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  const { id } = items[0];
  for (let i = 0; i < 2; i++) {
    const uploaded = await page.request.post(`/api/lineups/${id}/media`, {
      headers: { "Content-Type": "image/png" },
      data: await page.screenshot(),
    });
    expect(uploaded.status()).toBe(201);
  }
  const share = await page.request.put(`/api/lineups/${id}/share`);
  const { token } = await share.json();

  const popup = page.getByRole("dialog", { name: "Screenshots" });
  const next = popup.getByRole("button", { name: "Next screenshot" });
  const previous = popup.getByRole("button", { name: "Previous screenshot" });
  const first = page.getByRole("button", { name: /^Screenshot 1/ });

  /** The picture is loaded, not distorted, inside of the window and fills it in one direction. */
  async function expectLargePicture(name: string) {
    const picture = popup.getByRole("img", { name });
    await expect
      .poll(() => picture.evaluate((img: HTMLImageElement) => img.naturalWidth))
      .toBe(1920);
    // The popup grows while it opens.
    await expect
      .poll(async () => {
        const box = (await picture.boundingBox())!;
        const window = page.viewportSize()!;
        return (
          box.x >= 0 &&
          box.y >= 0 &&
          box.x + box.width <= window.width &&
          box.y + box.height <= window.height &&
          Math.abs(box.width / box.height - 16 / 9) < 0.02 &&
          (window.width - box.width <= 40 || window.height - box.height <= 80)
        );
      })
      .toBe(true);
  }

  await page.goto(`/lineups/${id}`);
  await first.click();
  await expectLargePicture("Screenshot 1");
  await expect(popup.getByText("1 / 2")).toBeVisible();
  await expect(previous).toBeDisabled();
  await next.click();
  await expectLargePicture("Screenshot 2");
  await expect(popup.getByText("2 / 2")).toBeVisible();
  await expect(next).toBeDisabled();
  await page.keyboard.press("ArrowLeft");
  await expect(popup.getByText("1 / 2")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(popup).toHaveCount(0);
  await expect(first).toBeFocused();

  // With the keyboard alone, and closed by the button.
  await page.keyboard.press("Enter");
  await expect(popup).toBeVisible();
  await popup.getByRole("button", { name: "Close" }).click();
  await expect(popup).toHaveCount(0);

  for (const viewport of [
    { width: 375, height: 700 },
    { width: 700, height: 375 },
  ]) {
    await page.setViewportSize(viewport);
    await page.goto(`/shared/lineups/${token}`);
    await first.click();
    await expectLargePicture("Screenshot 1");
    if (process.env.SHOTS) {
      await page.screenshot({
        path: `${process.env.SHOTS}/popup-${viewport.width}.png`,
      });
    }
    // Next to the popup.
    await page.mouse.click(3, 3);
    await expect(popup).toHaveCount(0);
    await expect(first).toBeFocused();
  }
  expect(context.pages()).toHaveLength(1);
});
