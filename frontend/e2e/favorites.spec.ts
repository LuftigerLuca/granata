import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test("the star works on the map, on the page of a lineup and in a set", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const star = page.getByRole("button", { name: "Favorite Window smoke" });
  const toggle = async () => {
    const saved = page.waitForResponse(
      (response) => response.url().endsWith("/favorite") && response.ok(),
    );
    await star.click();
    await saved;
  };

  await page.goto("/maps/mirage?mine=1");
  await expect(star).toHaveAttribute("aria-pressed", "false");
  await toggle();
  await expect(star).toHaveAttribute("aria-pressed", "true");

  await page.getByRole("link", { name: "Window smoke", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Window smoke" }),
  ).toBeVisible();
  await expect(star).toHaveAttribute("aria-pressed", "true");
  await toggle();
  await page.reload();
  await expect(star).toHaveAttribute("aria-pressed", "false");

  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  const created = await page.request.post("/api/sets", {
    data: { map: "mirage", name: "A execute" },
  });
  const { id } = await created.json();
  await page.request.put(`/api/sets/${id}/lineups/${items[0].id}`);
  await page.goto(`/sets/${id}`);
  await toggle();
  await page.reload();
  await expect(star).toHaveAttribute("aria-pressed", "true");

  // Somebody who opens the share does not see it.
  const { token } = await (
    await page.request.put(`/api/sets/${id}/share`)
  ).json();
  const shared = await page.request.get(`/api/shared/sets/${token}`);
  expect((await shared.json()).lineups[0].favorite).toBeUndefined();
});
