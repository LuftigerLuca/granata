import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

test("a round of the quiz on a phone, counted as a review", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  await page.getByRole("link", { name: "Quiz", exact: true }).click();

  await expect(page.getByText("Question 1 of 1")).toBeVisible();
  const check = page.getByRole("button", { name: "Check" });
  await expect(check).toBeInViewport({ ratio: 1 });
  await expect(check).toBeDisabled();
  const map = page.getByRole("application", { name: "Mirage radar" });
  const box = (await map.boundingBox())!;
  await map.tap({ position: { x: box.width * 0.1, y: box.height * 0.9 } });
  await expect(page.getByRole("button", { name: "Your guess" })).toBeVisible();
  await check.tap();

  await expect(page.getByText(/^Missed, \d+ m away$/)).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Throw position" }),
  ).toBeVisible();
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/quiz.png` });
  }
  await page.getByRole("button", { name: "Next" }).tap();

  await expect(
    page.getByRole("heading", { name: "Round complete" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Count as reviews" }).tap();
  await expect(
    page.getByText("The round counts for your learning status."),
  ).toBeVisible();
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  expect(items[0].progress.status).toBe("learning");
  expect(items[0].progress.dueOn).toBeDefined();
});
