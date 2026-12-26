import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test("a new account is told where to start", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());

  await expect(page.getByRole("link", { name: "Upload a demo" })).toBeVisible();
  await page.getByRole("link", { name: "Mirage", exact: true }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Mirage" }),
  ).toBeVisible();
});

test("the start page shows the maps and the latest set", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  // Unique, because the page shows the sets of all users.
  const set = `Set of ${uniqueUsername()}`;
  await page.request.post("/api/sets", { data: { map: "mirage", name: set } });

  await page.goto("/");
  const latest = page.getByRole("link", { name: set });
  await expect(latest).toContainText("Mirage");
  const map = page.getByRole("link", { name: "Mirage", exact: true });
  expect((await map.boundingBox())!.y).toBeLessThan(
    (await latest.boundingBox())!.y,
  );
  await expect(page.getByRole("button", { name: /invit/i })).toBeVisible();
  // The hint is only for users without lineups.
  await expect(page.getByRole("link", { name: "Upload a demo" })).toHaveCount(
    0,
  );
});

test("the pages for learning are gone", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  for (const path of ["/practice", "/quiz", "/progress"]) {
    expect((await page.goto(path))!.status()).toBe(404);
  }
});

for (const [device, width] of [
  ["a phone", 390],
  ["a desktop", 1280],
] as const) {
  test(`the navigation leads to every area on ${device}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.goto("/login");
    await expect(page.getByRole("navigation")).toHaveCount(0);
    await register(page, uniqueUsername(), createInvitationCode());

    const nav = page.getByRole("navigation", { name: "Main" });
    for (const [name, heading] of [
      ["Maps", "Maps"],
      ["Sets", "Sets"],
      ["Demos", "Your demos"],
    ]) {
      await nav.getByRole("link", { name }).click();
      await expect(
        page.getByRole("heading", { level: 1, name: heading }),
      ).toBeVisible();
      await expect(nav.locator("[aria-current=page]")).toHaveText(name);
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBeLessThanOrEqual(width);
    }
  });
}

test("the keyboard can skip the navigation", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/sets");
  // The list and the form load later; until then nothing on the page takes the focus.
  await expect(page.getByRole("textbox", { name: "Name" })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(
    page.getByRole("link", { name: "Skip to content" }),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");

  // The first element of the page, which can be the set of another user.
  await expect(page.getByRole("main").locator(":focus")).toHaveCount(1);
});
