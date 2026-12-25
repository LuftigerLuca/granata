import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  PASSWORD,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

/** The smallest PNG that is an image. */
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

test("a set is shared by link until its owner revokes it", async ({
  page,
  browser,
}) => {
  const owner = uniqueUsername();
  await register(page, owner, createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  const { items } = await (await page.request.get("/api/lineups")).json();
  const uploaded = await page.request.post(
    `/api/lineups/${items[0].id}/media`,
    { data: PNG, headers: { "Content-Type": "image/png" } },
  );
  expect(uploaded.status()).toBe(201);
  const created = await page.request.post("/api/sets", {
    data: { name: "A execute" },
  });
  const { id } = await created.json();
  await page.request.put(`/api/sets/${id}/lineups/${items[0].id}`);

  await page.goto(`/sets/${id}`);
  await page.getByRole("button", { name: "Create link" }).click();
  const link = page.getByRole("textbox", { name: "Link" });
  await expect(link).toHaveValue(/\/shared\/sets\/\w{26}$/);
  const url = await link.inputValue();

  // The guest has an account but is not logged in: the login leads to the set.
  const context = await browser.newContext();
  const guest = await context.newPage();
  const username = uniqueUsername();
  await register(guest, username, createInvitationCode());
  await guest.getByRole("button", { name: "Log out" }).click();
  await expect(guest).toHaveURL(/\/login$/);
  await guest.goto(url);
  await expect(guest).toHaveURL(/\/login\?next=/);
  await guest.getByLabel("Username").fill(username);
  await guest.getByLabel("Password").fill(PASSWORD);
  await guest.getByRole("button", { name: "Log in" }).click();

  await expect(guest).toHaveURL(url);
  await expect(guest.getByRole("heading", { name: "A execute" })).toBeVisible();
  await expect(guest.getByText(`Shared by ${owner}`)).toBeVisible();
  await guest.getByRole("link", { name: /Window smoke/ }).click();
  await expect(
    guest.getByRole("heading", { name: "Window smoke" }),
  ).toBeVisible();
  const shot = guest.getByRole("img", { name: /^Screenshot 1/ });
  await expect
    .poll(() => shot.evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBe(1920);
  await expect(guest.getByRole("link", { name: "Edit" })).toHaveCount(0);

  await page.getByRole("button", { name: "Stop sharing" }).click();
  await expect(page.getByText("This set is private.")).toBeVisible();
  await guest.goto(url);
  await expect(guest.getByText("This page could not be found.")).toBeVisible();
  await context.close();
});

test("a link to a lineup needs a login and only allows reading", async ({
  request,
  playwright,
  baseURL,
}) => {
  await registerViaApi(request);
  const created = await request.post("/api/lineups", {
    data: {
      map: "mirage",
      throwLayer: "default",
      targetLayer: "default",
      title: "Window smoke",
      grenadeType: "smoke",
      side: "t",
      technique: "jump",
      strength: "left_click",
      throw: { x: 1, y: 2 },
      target: { x: 3, y: 4 },
      pitch: 0,
      yaw: 0,
    },
  });
  const { id } = await created.json();
  const { token } = await (
    await request.put(`/api/lineups/${id}/share`)
  ).json();
  const shared = `/api/shared/lineups/${token}`;

  const other = await playwright.request.newContext({ baseURL });
  expect((await other.get(shared)).status()).toBe(401);
  await registerViaApi(other);
  const answer = await (await other.get(shared)).json();
  expect(answer.lineup.title).toBe("Window smoke");
  // The link opens nothing but itself, and the guest cannot revoke it.
  expect((await other.get(`/api/lineups/${id}`)).status()).toBe(404);
  expect((await other.delete(`/api/lineups/${id}`)).status()).toBe(404);
  expect((await other.delete(`/api/lineups/${id}/share`)).status()).toBe(404);
  expect((await other.get(shared)).status()).toBe(200);

  expect((await request.delete(`/api/lineups/${id}/share`)).status()).toBe(204);
  expect((await other.get(shared)).status()).toBe(404);
  await other.dispose();
});
