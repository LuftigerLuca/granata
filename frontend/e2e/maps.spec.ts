import { expect, test, type Locator } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

async function viewSize(svg: Locator) {
  const viewBox = (await svg.getAttribute("viewBox")) as string;
  return Number(viewBox.split(" ")[2]);
}

test("the maps need a login", async ({ page }) => {
  await page.goto("/maps/mirage");

  await expect(page).toHaveURL(/\/login$/);
});

test.describe("when logged in", () => {
  // The map is square and 766 pixels wide; with the default height of 720 a click
  // would land on "some visible point" and not in the middle of the map.
  test.use({ viewport: { width: 1280, height: 1000 } });

  test.beforeEach(async ({ page }) => {
    await register(page, uniqueUsername(), createInvitationCode());
  });

  test("the list leads to a map with its radar", async ({ page }) => {
    await page.goto("/maps");
    await expect(page.getByRole("main").getByRole("link")).toHaveCount(8);

    await page.getByRole("link", { name: "Mirage" }).click();

    await expect(page).toHaveURL(/\/maps\/mirage$/);
    const svg = page.getByRole("application", { name: "Mirage radar" });
    await expect(svg.locator("image")).toHaveAttribute(
      "href",
      "/radar/mirage.png",
    );
    await expect(page.getByRole("tablist")).toHaveCount(0);
  });

  test("the landing points show the throw positions and lead to the lineup", async ({
    page,
  }) => {
    await createLineup(page, { title: "Window smoke", grenadeType: "smoke" });
    // It lands at the same spot, a few units beside the first one.
    await createLineup(page, {
      title: "Window from T spawn",
      throw: { x: 1100, y: -200 },
      target: { x: -1180, y: -620 },
    });
    await createLineup(page, {
      title: "Short flash",
      grenadeType: "flash",
      throw: { x: 200, y: 200 },
      target: { x: -500, y: -1500 },
    });
    await createLineup(page, { title: "Vent smoke", map: "nuke" });

    await page.goto("/maps/mirage?mine=1");
    const svg = page.getByRole("application", { name: "Mirage radar" });
    await expect(svg.locator("[data-marker]")).toHaveCount(2);
    const smoke = page.getByRole("button", {
      name: "Window from T spawn, Window smoke (Smoke)",
    });
    const flash = page.getByRole("button", { name: "Short flash (Flash)" });
    await expect(smoke.locator("[data-grenade=smoke]")).toHaveCount(1);
    await expect(smoke.locator("[data-count]")).toHaveText("2");
    await expect(flash.locator("[data-grenade=flash]")).toHaveCount(1);

    await flash.click();

    const preview = page.getByRole("region", { name: "Preview" });
    await expect(preview).toContainText("Short flash");
    await expect(flash).toHaveAttribute("aria-pressed", "true");
    await expect(svg.locator("line")).toHaveCount(1);
    await expect(
      page.getByRole("button", { name: "Throw position of Short flash" }),
    ).toBeVisible();

    await smoke.click();
    await expect(preview).not.toContainText("Short flash");
    await expect(svg.locator("line")).toHaveCount(2);
    await page
      .getByRole("button", { name: "Throw position of Window smoke" })
      .click();
    await expect(svg.locator("line")).toHaveCount(1);
    await expect(preview).not.toContainText("Window from T spawn");
    await preview.getByRole("link", { name: "Open Window smoke" }).click();

    await expect(page).toHaveURL(/\/lineups\/[0-9a-f-]+$/);
    await expect(
      page.getByRole("heading", { name: "Window smoke" }),
    ).toBeVisible();
  });

  test("another map can be chosen on the page of a map", async ({ page }) => {
    await createLineup(page, { title: "Vent smoke", map: "nuke" });
    await page.goto("/maps/mirage?mine=1");

    await page
      .getByRole("navigation", { name: "Maps" })
      .getByRole("link", { name: "Nuke" })
      .click();

    await expect(page).toHaveURL(/\/maps\/nuke\?mine=1$/);
    await expect(
      page.getByRole("button", { name: "Vent smoke (Smoke)" }),
    ).toBeVisible();
  });

  test("zooming with the buttons and the wheel", async ({ page }) => {
    await page.goto("/maps/mirage?mine=1");
    const svg = page.getByRole("application", { name: "Mirage radar" });
    expect(await viewSize(svg)).toBe(1024);

    await page.getByRole("button", { name: "Zoom in" }).click();
    const afterButton = await viewSize(svg);
    expect(afterButton).toBeLessThan(1024);

    await svg.hover();
    await page.mouse.wheel(0, -300);
    await expect.poll(() => viewSize(svg)).toBeLessThan(afterButton);

    await page.getByRole("button", { name: "Reset view" }).click();
    expect(await viewSize(svg)).toBe(1024);
  });

  test("dragging moves the view and keeps the selection", async ({ page }) => {
    await createLineup(page, { title: "Window smoke" });
    await page.goto("/maps/mirage?mine=1");
    const svg = page.getByRole("application", { name: "Mirage radar" });
    const marker = page.getByRole("button", { name: "Window smoke (Smoke)" });
    await marker.click();
    await page.getByRole("button", { name: "Zoom in" }).click();
    const box = (await svg.boundingBox())!;
    const before = (await svg.getAttribute("viewBox"))!;

    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(
      box.x + box.width / 2 - 120,
      box.y + box.height / 2 - 60,
      { steps: 8 },
    );
    await page.mouse.up();

    expect(await svg.getAttribute("viewBox")).not.toBe(before);
    await expect(marker).toHaveAttribute("aria-pressed", "true");
  });

  test("a map with two levels has a level switch", async ({ page }) => {
    await createLineup(page, {
      title: "Vent smoke",
      map: "nuke",
      targetLayer: "lower",
    });
    await page.goto("/maps/nuke?mine=1");
    const marker = page.getByRole("button", { name: "Vent smoke (Smoke)" });
    const svg = page.getByRole("application", { name: "Nuke radar" });
    await expect(svg.locator("image")).toHaveAttribute(
      "href",
      "/radar/nuke.png",
    );
    await expect(marker).toHaveCount(0);

    await page.getByRole("tab", { name: "Lower" }).click();

    await expect(svg.locator("image")).toHaveAttribute(
      "href",
      "/radar/nuke_lower.png",
    );
    await marker.click();
    await expect(page.getByRole("region", { name: "Preview" })).toContainText(
      "thrown from Upper",
    );
  });
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

  test("the map fits the screen and a tap on a marker opens the preview", async ({
    page,
  }) => {
    await register(page, uniqueUsername(), createInvitationCode());
    await createLineup(page, { title: "Window smoke" });
    await page.goto("/maps/mirage?mine=1");
    const svg = page.getByRole("application", { name: "Mirage radar" });

    const box = (await svg.boundingBox())!;
    expect(box.width).toBeLessThanOrEqual(390);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(390);
    await expect(page.getByRole("button", { name: "Zoom in" })).toBeVisible();

    await page.getByRole("button", { name: "Window smoke (Smoke)" }).tap();

    await expect(
      page.getByRole("link", { name: "Open Window smoke" }),
    ).toBeVisible();
  });
});
