import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

/** The smallest PNG that is an image. */
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

test("a shared set is copied once and outlives the original", async ({
  page,
  browser,
}) => {
  // The owner shares a set with one lineup that has a screenshot.
  const owner = uniqueUsername();
  await register(page, owner, createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const api = page.request;
  const { items } = await (await api.get("/api/lineups?mine=true")).json();
  const lineup = `/api/lineups/${items[0].id}`;
  const uploaded = await api.post(`${lineup}/media`, {
    data: PNG,
    headers: { "Content-Type": "image/png" },
  });
  expect(uploaded.status()).toBe(201);
  const created = await api.post("/api/sets", {
    data: { map: "mirage", name: "A execute" },
  });
  const set = `/api/sets/${(await created.json()).id}`;
  await api.put(`${set}/lineups/${items[0].id}`);
  const { token } = await (await api.put(`${set}/share`)).json();

  const context = await browser.newContext();
  const guest = await context.newPage();
  await register(guest, uniqueUsername(), createInvitationCode());
  await guest.goto(`/shared/sets/${token}`);
  await guest.getByRole("button", { name: "Add to your library" }).click();

  await expect(guest).toHaveURL(/\/sets\/[0-9a-f-]+$/);
  const copy = guest.url();
  await expect(guest.getByText(`Copied from ${owner}`)).toBeVisible();

  // The second time the shared page leads to the copy.
  await guest.goto(`/shared/sets/${token}`);
  await guest.getByRole("link", { name: "Open in your library" }).click();
  await expect(guest).toHaveURL(copy);
  const again = await guest.request.post(`/api/shared/sets/${token}/copy`);
  expect(again.status()).toBe(200);

  expect((await api.delete(set)).status()).toBe(204);
  expect((await api.delete(lineup)).status()).toBe(204);
  await guest.reload();
  await guest.getByRole("link", { name: "Window smoke" }).click();
  await expect(guest.getByRole("link", { name: "Edit" })).toBeVisible();
  // Exact: Next.js keeps the page of the set, which names the owner too, hidden in the DOM.
  await expect(guest.getByText(owner, { exact: true })).toBeVisible();
  const shot = guest.getByRole("img", { name: /^Screenshot 1/ });
  await expect
    .poll(() => shot.evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBe(1920);
  await context.close();
});

test("copying needs a login and a valid link", async ({
  request,
  playwright,
  baseURL,
}) => {
  const visitor = await playwright.request.newContext({ baseURL });
  const url = "/api/shared/lineups/unknown/copy";
  expect((await visitor.post(url)).status()).toBe(401);
  await visitor.dispose();

  await registerViaApi(request);
  expect((await request.post(url)).status()).toBe(404);
});
