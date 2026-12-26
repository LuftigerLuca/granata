import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  uniqueUsername,
} from "./support";

test("a team builds a set together until a member leaves", async ({
  page,
  browser,
}) => {
  const [owner, member] = [uniqueUsername(), uniqueUsername()];
  const other = await browser.newPage();
  await register(other, member, createInvitationCode());
  await register(page, owner, createInvitationCode());
  await createLineup(page, { title: "Window smoke" });
  await createLineup(other, { title: "Vent smoke", map: "nuke" });

  const team = await (
    await page.request.post("/api/teams", { data: { name: "Five Stack" } })
  ).json();
  const added = await page.request.post(`/api/teams/${team.id}/members`, {
    data: { username: member, role: "editor" },
  });
  expect(added.ok()).toBe(true);
  const set = await (
    await page.request.post("/api/sets", { data: { name: "A execute" } })
  ).json();

  // The owner adds a lineup and gives the set to the team.
  await page.goto(`/sets/${set.id}`);
  const items = page.getByRole("region", { name: "Lineups" });
  await page
    .getByRole("combobox", { name: "Add a lineup" })
    .selectOption("Window smoke");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(items.getByRole("listitem")).toHaveCount(1);
  expect((await other.request.get(`/api/sets/${set.id}`)).status()).toBe(404);
  await page
    .getByRole("combobox", { name: "Share with a team" })
    .selectOption("Five Stack");
  await page.getByRole("button", { name: "Share", exact: true }).click();
  await expect(page.getByText("“Five Stack” can see this set.")).toBeVisible();

  // The member finds it, adds an own lineup and learns the one of the owner.
  await other.goto(`/teams/${team.id}`);
  await other.getByRole("link", { name: /A execute/ }).click();
  await expect(
    other.getByText(`Set of ${owner} in “Five Stack”`),
  ).toBeVisible();
  await expect(other.getByRole("region", { name: "Sharing" })).toHaveCount(0);
  await other
    .getByRole("combobox", { name: "Add a lineup" })
    .selectOption("Vent smoke");
  await other.getByRole("button", { name: "Add", exact: true }).click();
  await expect(
    other.getByRole("region", { name: "Lineups" }).getByRole("listitem"),
  ).toHaveCount(2);
  await other.getByRole("link", { name: "Window smoke" }).click();
  await expect(
    other.getByRole("heading", { level: 1, name: "Window smoke" }),
  ).toBeVisible();
  await expect(other.getByRole("link", { name: "Edit" })).toHaveCount(0);
  const saved = other.waitForResponse((r) => r.url().endsWith("/progress"));
  await other
    .getByRole("main")
    .getByRole("combobox", { name: "Learning status of Window smoke" })
    .selectOption("Learning");
  expect((await saved).ok()).toBe(true);
  const due = await (await other.request.get("/api/reviews/due")).json();
  expect(JSON.stringify(due)).toContain("Window smoke");

  await page.reload();
  await expect(items.getByRole("listitem")).toHaveCount(2);
  await expect(items).toContainText(`by ${member}`);

  // The lineup of the member leaves with them.
  await other.goto(`/teams/${team.id}`);
  await other.getByRole("button", { name: "Leave team" }).click();
  await other
    .getByRole("alertdialog")
    .getByRole("button", { name: "Leave" })
    .click();
  await expect(other).toHaveURL(/\/teams$/);
  expect((await other.request.get(`/api/sets/${set.id}`)).status()).toBe(404);
  await other.close();
  await page.reload();
  await expect(items.getByRole("listitem")).toHaveText([/Window smoke/]);
});
