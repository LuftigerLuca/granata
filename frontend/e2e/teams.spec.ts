import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  formError,
  register,
  uniqueUsername,
} from "./support";

test("an owner builds a team and a member leaves it", async ({
  page,
  browser,
}) => {
  const [owner, member] = [uniqueUsername(), uniqueUsername()];
  const other = await browser.newPage();
  await register(other, member, createInvitationCode());
  await register(page, owner, createInvitationCode());

  await page.getByRole("link", { name: "Teams", exact: true }).click();
  await expect(page.getByText("You are in no team yet.")).toBeVisible();
  await page
    .getByRole("textbox", { name: "Name", exact: true })
    .fill("Five Stack");
  await page.getByRole("button", { name: "Create team" }).click();
  await expect(page).toHaveURL(/\/teams\/[0-9a-f-]+$/);
  const url = page.url();

  // A team is invisible to everybody who is not in it.
  const id = url.split("/").at(-1);
  expect((await other.request.get(`/api/teams/${id}`)).status()).toBe(404);

  await page.getByRole("textbox", { name: "Username" }).fill("nobody_at_all");
  await page.getByRole("button", { name: "Add member" }).click();
  await expect(formError(page, "no user with this name")).toBeVisible();
  await page.getByRole("textbox", { name: "Username" }).fill(member);
  await page.getByRole("button", { name: "Add member" }).click();
  const role = page.getByLabel(`Role of ${member}`);
  await expect(role).toHaveValue("viewer");
  await role.selectOption("Can edit");
  await expect(role).toBeEnabled();
  await page.reload();
  await expect(role).toHaveValue("editor");

  await other.goto("/teams");
  await other.getByRole("link", { name: /Five Stack/ }).click();
  await expect(other.getByRole("main").getByRole("listitem")).toHaveText([
    `${owner}Owner`,
    `${member}Can edit`,
  ]);
  await expect(other.getByRole("button", { name: "Rename" })).toHaveCount(0);
  expect((await other.request.delete(`/api/teams/${id}`)).status()).toBe(403);
  await other.getByRole("button", { name: "Leave team" }).click();
  await other
    .getByRole("alertdialog")
    .getByRole("button", { name: "Leave" })
    .click();
  await expect(other).toHaveURL(/\/teams$/);
  await expect(other.getByText("You are in no team yet.")).toBeVisible();
  await other.close();

  await page.reload();
  await expect(page.getByRole("main").getByRole("listitem")).toHaveText([
    `${owner}Owner`,
  ]);
  await page.getByRole("button", { name: "Delete team" }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Delete" })
    .click();
  await expect(page).toHaveURL(/\/teams$/);
  await expect(page.getByText("You are in no team yet.")).toBeVisible();
});
