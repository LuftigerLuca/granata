import { expect, test, type Page } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

/** Stores lineups that the user wants to learn, so they are due. */
async function learn(page: Page, ...titles: string[]) {
  for (const title of titles) {
    await createLineup(page, { title });
  }
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  for (const { id } of items) {
    const response = await page.request.patch(`/api/lineups/${id}/progress`, {
      data: { status: "learning" },
    });
    expect(response.ok()).toBe(true);
  }
}

test("a complete session, from the start page to the summary", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await learn(page, "Window smoke", "Jungle smoke");
  await page.goto("/");
  await page.getByRole("link", { name: "Practice 2 due lineups" }).click();

  await expect(page.getByText("Lineup 1 of 2")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Window smoke" }),
  ).toBeVisible();
  await expect(page.getByText("Jump throw")).toBeHidden();
  await page.getByRole("button", { name: "Show solution" }).click();
  await expect(page.getByText("Jump throw")).toBeVisible();
  await page.getByRole("button", { name: "Good" }).click();

  await expect(page.getByText("Lineup 2 of 2")).toBeVisible();
  await page.getByRole("button", { name: "Show solution" }).click();
  await page.getByRole("button", { name: "Again" }).click();

  await expect(
    page.getByRole("heading", { name: "Session complete" }),
  ).toBeVisible();
  await expect(page.getByText("You reviewed 2 lineups.")).toBeVisible();
  const reviewed = page.getByRole("list", { name: "Reviewed lineups" });
  await expect(reviewed.getByRole("listitem")).toHaveText([
    /^Window smokeGoodNext on /,
    /^Jungle smokeAgainNext on /,
  ]);

  // Both are planned for tomorrow, so nothing is left for today.
  await page.goto("/practice");
  await expect(page.getByText("Nothing to practice today.")).toBeVisible();
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

  test("the grades are in reach without scrolling", async ({ page }) => {
    await register(page, uniqueUsername(), createInvitationCode());
    await learn(page, "Window smoke");
    await page.goto("/practice");

    await page.getByRole("button", { name: "Show solution" }).tap();

    const good = page.getByRole("button", { name: "Good" });
    await expect(good).toBeInViewport({ ratio: 1 });
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(390);
    if (process.env.SHOTS) {
      await page.screenshot({ path: `${process.env.SHOTS}/solution.png` });
    }
    await good.tap();
    await expect(page.getByText("You reviewed 1 lineup.")).toBeVisible();
  });
});
