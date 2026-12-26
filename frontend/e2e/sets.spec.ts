import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

test("a user collects lineups of a map in a set, sorts them and deletes the set", async ({
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  await createLineup(page, { title: "Vent smoke" });
  // Unique, because the lineups of all users are offered.
  const elsewhere = `Smoke of ${uniqueUsername()}`;
  await createLineup(page, { title: elsewhere, map: "nuke" });

  await page.getByRole("link", { name: "Sets", exact: true }).click();
  await page.getByRole("combobox", { name: "Map" }).selectOption("Mirage");
  await page.getByRole("textbox", { name: "Name" }).fill("A execute");
  await page.getByRole("button", { name: "Create set" }).click();

  await expect(page).toHaveURL(/\/sets\/[0-9a-f-]+$/);
  await expect(page.getByRole("heading", { name: "A execute" })).toBeVisible();
  await expect(
    page.getByRole("main").getByRole("link", { name: "Mirage" }),
  ).toHaveAttribute("href", "/maps/mirage");
  const items = page.getByRole("main").getByRole("listitem");
  const picker = page.getByRole("combobox", { name: "Add a lineup" });
  await expect(picker.getByRole("option", { name: elsewhere })).toHaveCount(0);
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
  await expect(page.getByRole("combobox", { name: "Map" })).toHaveCount(0);
  await page.getByRole("textbox", { name: "Name" }).fill("B execute");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("heading", { name: "B execute" })).toBeVisible();

  await page.getByRole("main").getByRole("link", { name: "Sets" }).click();
  const link = page
    .getByRole("region", { name: "Mirage" })
    .getByRole("link", { name: /B execute/ });
  await expect(link).toContainText("1 lineup");
  await link.click();
  await page.getByRole("link", { name: "Edit" }).click();
  await page.getByRole("button", { name: "Delete set" }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Delete" })
    .click();
  await expect(page).toHaveURL(/\/sets$/);
  await expect(link).toHaveCount(0);
});

test("a set and its lineups stay on one map", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const api = page.request;
  await createLineup(page, { title: "Vent smoke", map: "nuke" });
  const [lineup] = (await (await api.get("/api/lineups?mine=true")).json())
    .items;
  const create = async (map: string) =>
    api.post("/api/sets", { data: { map, name: "Execute" } });
  expect((await create("atlantis")).status()).toBe(400);
  const [mirage, nuke] = [
    await (await create("mirage")).json(),
    await (await create("nuke")).json(),
  ];

  const add = (set: { id: string }) =>
    api.put(`/api/sets/${set.id}/lineups/${lineup.id}`);
  const refused = await add(mirage);
  expect(refused.status()).toBe(409);
  expect((await refused.json()).code).toBe("other_map");
  expect((await add(nuke)).status()).toBe(204);

  const change = (data: object) =>
    api.put(`/api/lineups/${lineup.id}`, { data: { ...lineup, ...data } });
  expect((await change({ map: "mirage" })).status()).toBe(409);
  expect((await change({ title: "Ramp smoke" })).status()).toBe(200);
});

test("nobody else can change a set", async ({
  request,
  playwright,
  baseURL,
}) => {
  await registerViaApi(request);
  const created = await request.post("/api/sets", {
    data: { map: "mirage", name: "Mine" },
  });
  expect(created.status()).toBe(201);
  const { id } = await created.json();

  const other = await playwright.request.newContext({ baseURL });
  await registerViaApi(other);
  const url = `/api/sets/${id}`;
  expect((await other.get(url)).status()).toBe(200);
  expect((await other.put(url, { data: { name: "X" } })).status()).toBe(403);
  expect((await other.delete(url)).status()).toBe(403);
  await other.dispose();

  const { set } = await (await request.get(url)).json();
  expect(set.name).toBe("Mine");
});

test("everybody sees the sets and lineups of the others", async ({
  page,
  browser,
}) => {
  const [owner, reader] = [uniqueUsername(), uniqueUsername()];
  await register(page, owner, createInvitationCode());
  const title = `Smoke of ${owner}`;
  await createLineup(page, { title });
  const { items } = await (
    await page.request.get("/api/lineups?mine=true")
  ).json();
  const name = `Set of ${owner}`;
  const created = await page.request.post("/api/sets", {
    data: { map: "mirage", name },
  });
  const { id } = await created.json();
  await page.request.put(`/api/sets/${id}/lineups/${items[0].id}`);

  const other = await browser.newPage();
  await register(other, reader, createInvitationCode());
  await other.goto("/sets");
  await other.getByRole("link", { name }).click();
  await expect(other.getByRole("link", { name: title })).toBeVisible();
  await expect(other.getByRole("link", { name: "Edit" })).toHaveCount(0);
  await expect(other.getByRole("region", { name: "Sharing" })).toHaveCount(0);

  // The reader learns the lineup and puts it into an own set.
  await other.request.patch(`/api/lineups/${items[0].id}/progress`, {
    data: { status: "learning" },
  });
  const due = await (await other.request.get("/api/reviews/due")).json();
  expect(due.items).toHaveLength(1);
  const own = await other.request.post("/api/sets", {
    data: { map: "mirage", name: "Mine" },
  });
  await other.goto(`/sets/${(await own.json()).id}`);
  await other
    .getByRole("combobox", { name: "Add a lineup" })
    .selectOption(`${title} (by ${owner})`);
  await other.getByRole("button", { name: "Add", exact: true }).click();
  await expect(
    other.getByRole("region", { name: "Lineups" }).getByRole("listitem"),
  ).toContainText([`by ${owner}`]);

  await other.goto("/maps/mirage");
  await expect(other.getByRole("link", { name: title })).toBeVisible();
  await other.setViewportSize({ width: 390, height: 844 });
  expect(
    await other.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (process.env.SHOTS) {
    await other.screenshot({ path: `${process.env.SHOTS}/others.png` });
    await other
      .getByRole("region", { name: "Lineups" })
      .getByRole("listitem")
      .first()
      .screenshot({ path: `${process.env.SHOTS}/row.png` });
  }
  await other.getByRole("button", { name: "Only mine" }).click();
  await expect(other.getByRole("status")).toHaveText("0 lineups");
  await other.close();
});
