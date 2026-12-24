import { expect, test, type Locator } from "@playwright/test";
import { createInvitationCode, register, uniqueUsername } from "./support";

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

  test("a click places a marker and a click on the marker selects it", async ({
    page,
  }) => {
    await page.goto("/maps/mirage");
    const svg = page.getByRole("application", { name: "Mirage radar" });
    const status = page.getByRole("status");
    await expect(status).toHaveText("Click the map to place a marker.");

    const box = (await svg.boundingBox())!;
    expect(box.y + box.height).toBeLessThanOrEqual(1000); // the whole map is visible
    await svg.click({ position: { x: box.width / 2, y: box.height / 2 } }); // pixel (512, 512)

    const marker = page.getByRole("button", { name: /^Position / });
    await expect(marker).toBeVisible();
    await expect(status).toHaveText(/^Marker at -?\d+, -?\d+ \(default\)$/);
    // Mirage: x = -3230 + 512 * 5 = -670, y = 1713 - 512 * 5 = -847, give or take the click's pixel
    const [x, y] = (await status.innerText()).match(/-?\d+/g)!.map(Number);
    expect(Math.abs(x - -670)).toBeLessThan(15);
    expect(Math.abs(y - -847)).toBeLessThan(15);

    await marker.click();

    await expect(status).toHaveText(/^Selected marker at /);
    await expect(marker).toHaveAttribute("aria-pressed", "true");
  });

  test("zooming with the buttons and the wheel", async ({ page }) => {
    await page.goto("/maps/mirage");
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

  test("dragging moves the view and does not place a marker", async ({
    page,
  }) => {
    await page.goto("/maps/mirage");
    const svg = page.getByRole("application", { name: "Mirage radar" });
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
    await expect(page.getByRole("status")).toHaveText(
      "Click the map to place a marker.",
    );
    await expect(page.getByRole("button", { name: /^Position / })).toHaveCount(
      0,
    );
  });

  test("a map with two levels has a level switch", async ({ page }) => {
    await page.goto("/maps/nuke");
    const svg = page.getByRole("application", { name: "Nuke radar" });
    await expect(svg.locator("image")).toHaveAttribute(
      "href",
      "/radar/nuke.png",
    );

    await page.getByRole("tab", { name: "Lower" }).click();

    await expect(svg.locator("image")).toHaveAttribute(
      "href",
      "/radar/nuke_lower.png",
    );
    await svg.click();
    await expect(page.getByRole("status")).toHaveText(/\(lower\)$/);
  });
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

  test("the map fits the screen and a tap places a marker", async ({
    page,
  }) => {
    await register(page, uniqueUsername(), createInvitationCode());
    await page.goto("/maps/mirage");
    const svg = page.getByRole("application", { name: "Mirage radar" });

    const box = (await svg.boundingBox())!;
    expect(box.width).toBeLessThanOrEqual(390);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(390);
    await expect(page.getByRole("button", { name: "Zoom in" })).toBeVisible();

    await svg.tap();

    await expect(
      page.getByRole("button", { name: /^Position / }),
    ).toBeVisible();
  });
});
