import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

test("a user collects lineups in a set, sorts them and deletes the set", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  await createLineup(page, { title: "Vent smoke", map: "nuke" });

  await page.getByRole("link", { name: "Sets", exact: true }).click();
  await expect(page.getByText("You have no sets yet.")).toBeVisible();
  await page.getByRole("textbox", { name: "Name" }).fill("A execute");
  await page.getByRole("button", { name: "Create set" }).click();

  await expect(page).toHaveURL(/\/sets\/[0-9a-f-]+$/);
  await expect(page.getByRole("heading", { name: "A execute" })).toBeVisible();
  const items = page.getByRole("main").getByRole("listitem");
  const picker = page.getByRole("combobox", { name: "Add a lineup" });
  for (const [index, title] of ["Window smoke", "Vent smoke"].entries()) {
    await picker.selectOption(title);
    await page.getByRole("button", { name: "Add", exact: true }).click();
    await expect(items).toHaveCount(index + 1);
  }
  await expect(items).toHaveText([/Window smoke/, /Vent smoke/]);

  await page.getByRole("button", { name: "Move Vent smoke up" }).click();
  await expect(items).toHaveText([/Vent smoke/, /Window smoke/]);
  await page.reload();
  await expect(items).toHaveText([/Vent smoke/, /Window smoke/]);

  await page
    .getByRole("button", { name: "Remove Vent smoke from the set" })
    .click();
  await expect(items).toHaveText([/Window smoke/]);

  await page.getByRole("link", { name: "Edit" }).click();
  await page.getByRole("textbox", { name: "Name" }).fill("B execute");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("heading", { name: "B execute" })).toBeVisible();

  await page.getByRole("main").getByRole("link", { name: "Sets" }).click();
  const link = page.getByRole("link", { name: /B execute/ });
  await expect(link).toContainText("1 lineup");
  await link.click();
  await page.getByRole("link", { name: "Edit" }).click();
  await page.getByRole("button", { name: "Delete set" }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Delete" })
    .click();
  await expect(page).toHaveURL(/\/sets$/);
  await expect(page.getByText("You have no sets yet.")).toBeVisible();
});

test("nobody else can see or change a set", async ({
  request,
  playwright,
  baseURL,
}) => {
  await registerViaApi(request);
  const created = await request.post("/api/sets", { data: { name: "Mine" } });
  expect(created.status()).toBe(201);
  const { id } = await created.json();

  const other = await playwright.request.newContext({ baseURL });
  await registerViaApi(other);
  const url = `/api/sets/${id}`;
  expect(await (await other.get("/api/sets")).json()).toEqual([]);
  expect((await other.get(url)).status()).toBe(404);
  expect((await other.put(url, { data: { name: "X" } })).status()).toBe(404);
  expect((await other.delete(url)).status()).toBe(404);
  await other.dispose();

  const { set } = await (await request.get(url)).json();
  expect(set.name).toBe("Mine");
});
