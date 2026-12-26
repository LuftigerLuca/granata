import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test("the learning status is changed in the lists and on the page of a lineup", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const status = page.getByRole("combobox", {
    name: "Learning status of Window smoke",
  });
  const favorite = page.getByRole("button", { name: "Favorite Window smoke" });
  const saved = () =>
    page.waitForResponse(
      (response) => response.url().endsWith("/progress") && response.ok(),
    );

  await page.goto("/maps/mirage?mine=1");
  await expect(status).toHaveValue("new");
  let answer = saved();
  await status.selectOption("Learning");
  await answer;

  await page.getByRole("link", { name: "Window smoke", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Window smoke" }),
  ).toBeVisible();
  await expect(status).toHaveValue("learning");
  answer = saved();
  await favorite.click();
  await answer;

  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  expect(items[0].progress).toEqual({ status: "learning", favorite: true });
  const created = await page.request.post("/api/sets", {
    data: { map: "mirage", name: "A execute" },
  });
  const { id } = await created.json();
  await page.request.put(`/api/sets/${id}/lineups/${items[0].id}`);
  await page.goto(`/sets/${id}`);
  await expect(status).toHaveValue("learning");
  await expect(favorite).toHaveAttribute("aria-pressed", "true");

  // Somebody who opens the share does not see it.
  const { token } = await (
    await page.request.put(`/api/sets/${id}/share`)
  ).json();
  const shared = await page.request.get(`/api/shared/sets/${token}`);
  expect((await shared.json()).lineups[0].progress).toBeUndefined();
});
