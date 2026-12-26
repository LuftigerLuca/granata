import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test.use({ viewport: { width: 390, height: 844 } });

test("the overview counts the lineups and follows a review", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  await createLineup(page, { title: "Ramp flash", grenadeType: "flash" });
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  const smoke = items.find(
    (lineup: { title: string }) => lineup.title === "Window smoke",
  );
  await page.request.patch(`/api/lineups/${smoke.id}/progress`, {
    data: { status: "learning" },
  });
  await page.goto("/");
  await page.getByRole("link", { name: "Progress", exact: true }).click();

  await expect(page.getByText("0 of 2 lineups known").first()).toBeVisible();
  const row = page
    .getByRole("table", { name: "Progress on Mirage" })
    .getByRole("row", { name: /^Smoke/ });
  await expect(row.getByRole("cell")).toHaveText(["0", "1", "0", "1"]);
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/progress.png` });
  }

  await page.getByRole("link", { name: "Practice 1 due lineup" }).click();
  await page.getByRole("button", { name: "Show solution" }).click();
  await page.getByRole("button", { name: "Good" }).click();
  await expect(page.getByText("You reviewed 1 lineup.")).toBeVisible();

  await page.goto("/progress");
  await expect(row.getByRole("cell")).toHaveText(["0", "1", "0", "0"]);
  await expect(page.getByText("Nothing to practice today.")).toBeVisible();
});
