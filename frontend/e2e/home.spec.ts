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
  await page.getByRole("link", { name: "Choose a map" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Maps" }),
  ).toBeVisible();
});

test("the start page shows what is due and the latest set", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  await page.request.patch(`/api/lineups/${items[0].id}/progress`, {
    data: { status: "learning" },
  });
  // Unique, because the page shows the sets of all users.
  const set = `Set of ${uniqueUsername()}`;
  await page.request.post("/api/sets", { data: { map: "mirage", name: set } });

  await page.goto("/");
  await expect(page.getByText("0 of 1 lineup known")).toBeVisible();
  await expect(page.getByRole("link", { name: set })).toContainText("Mirage");
  await page.getByRole("link", { name: "Practice 1 due lineup" }).click();
  await page.getByRole("button", { name: "Show solution" }).click();
  await page.getByRole("button", { name: "Good" }).click();
  await expect(page.getByText("You reviewed 1 lineup.")).toBeVisible();

  // The start page follows without a reload.
  await page.getByRole("link", { name: "Granata" }).click();
  await expect(
    page.getByRole("link", { name: "Play the map quiz" }),
  ).toBeVisible();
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
      ["Practice", "Practice"],
      ["Quiz", "Map quiz"],
      ["Progress", "Your progress"],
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
