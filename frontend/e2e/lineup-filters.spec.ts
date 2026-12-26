import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test("the lineups can be filtered, and the filters live in the URL", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke", tags: ["mid", "exec"] });
  await createLineup(page, {
    title: "Short flash",
    grenadeType: "flash",
    side: "ct",
    tags: ["mid"],
    throw: { x: 200, y: 200 },
    target: { x: -500, y: -1500 },
  });
  await createLineup(page, {
    title: "Ramp molotov",
    description: "Over the window",
    grenadeType: "molotov",
    throw: { x: 0, y: -1500 },
    target: { x: 300, y: -800 },
  });
  await page.goto("/maps/mirage?mine=1");
  const markers = page
    .locator("[data-grenade]")
    .and(page.locator("[data-marker] *"));
  const status = page.getByRole("status");
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  await expect(status).toHaveText("3 lineups");
  await expect(markers).toHaveCount(3);

  // The view of the map survives a change of the filters.
  await button("Zoom in").click();
  const svg = page.getByRole("application", { name: "Mirage radar" });
  const view = (await svg.getAttribute("viewBox"))!;

  // Two quick changes in a row both count.
  await button("Smoke").click();
  await button("Flash").click();
  await expect(page).toHaveURL(/\?type=smoke&type=flash&mine=1$/);
  await expect(status).toHaveText("2 lineups");
  await expect(markers).toHaveCount(2);
  expect(await svg.getAttribute("viewBox")).toBe(view);

  await button("mid").click();
  await page.getByRole("combobox", { name: "Side" }).selectOption("CT");
  await expect(status).toHaveText("1 lineup");
  await expect(page.getByRole("link", { name: "Short flash" })).toBeVisible();

  await page.reload();
  await expect(page).toHaveURL(
    /\?type=smoke&type=flash&side=ct&tag=mid&mine=1$/,
  );
  await expect(status).toHaveText("1 lineup");
  await expect(button("Flash")).toHaveAttribute("aria-pressed", "true");

  await button("Reset filters").click();
  await expect(page).toHaveURL(/\/maps\/mirage$/);
  await button("Only mine").click();
  await expect(status).toHaveText("3 lineups");
  await page.getByRole("searchbox").fill("WINDOW");
  await page.getByRole("searchbox").press("Enter");
  await expect(page).toHaveURL(/\/maps\/mirage\?q=WINDOW&mine=1$/);
  await expect(status).toHaveText("2 lineups");

  await button("HE grenade").click();
  await expect(page.getByText(/match the filters/)).toBeVisible();
});

test("a URL with invalid filters shows the lineups", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });

  await page.goto("/maps/mirage?type=decoy&side=x&tag=-&q=%00&mine=1");

  await expect(page.getByRole("status")).toHaveText("1 lineup");
});
