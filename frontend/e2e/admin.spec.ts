import { expect, test, type Browser, type Page } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  formError,
  makeAdmin,
  PASSWORD,
  register,
  uniqueUsername,
} from "./support";

const NEW_PASSWORD = "another perfectly fine password";

/** A new user in a browser of their own. */
async function newUser(browser: Browser) {
  const page = await (await browser.newContext()).newPage();
  const username = uniqueUsername();
  await register(page, username, createInvitationCode());
  return { page, username };
}

/** Registers an admin and opens the accounts through the link on top. */
async function openAccounts(page: Page) {
  const admin = uniqueUsername();
  await register(page, admin, createInvitationCode());
  await expect(page.getByRole("link", { name: "Admin" })).toHaveCount(0);
  makeAdmin(admin);
  await page.reload();
  await page.getByRole("link", { name: "Admin", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Accounts" })).toBeVisible();
  return admin;
}

async function logIn(page: Page, username: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Log in" }).click();
}

test("the admin area does not exist for a user", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());

  await page.goto("/admin");
  await expect(page.getByText("This page could not be found.")).toBeVisible();
  expect((await page.request.get("/api/admin/users")).status()).toBe(403);
});

test("an admin creates a link for a new password", async ({
  page,
  browser,
}) => {
  const user = await newUser(browser);
  await openAccounts(page);

  await page
    .getByRole("button", { name: `Reset the password of ${user.username}` })
    .click();
  const link = await page
    .getByRole("textbox", {
      name: `Link for a new password of ${user.username}`,
    })
    .inputValue();

  // The user is somewhere else, without a session.
  const guest = await (await browser.newContext()).newPage();
  const setPassword = async () => {
    await guest.goto(link);
    await guest.getByLabel("New password").fill(NEW_PASSWORD);
    await guest.getByRole("button", { name: "Set password" }).click();
  };
  await setPassword();
  await expect(guest.getByText("Your new password is set")).toBeVisible();

  // All old sessions have ended, and only the new password works.
  await user.page.goto("/");
  await expect(user.page).toHaveURL(/\/login$/);
  await logIn(guest, user.username, PASSWORD);
  await expect(formError(guest, "Wrong username or password.")).toBeVisible();
  await logIn(guest, user.username, NEW_PASSWORD);
  await expect(guest.getByText(`Signed in as ${user.username}`)).toBeVisible();

  await guest.goto("/login");
  await setPassword();
  await expect(formError(guest, "already used")).toBeVisible();
});

test("an admin blocks and unblocks an account", async ({ page, browser }) => {
  const user = await newUser(browser);
  await openAccounts(page);
  const row = page.getByRole("listitem", { name: user.username });

  await row.getByRole("button", { name: `Block ${user.username}` }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Block" })
    .click();
  await expect(row.getByText("Blocked")).toBeVisible();

  await user.page.goto("/");
  await expect(user.page).toHaveURL(/\/login$/);
  await logIn(user.page, user.username, PASSWORD);
  await expect(formError(user.page, "This account is blocked.")).toBeVisible();

  await row.getByRole("button", { name: `Unblock ${user.username}` }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Unblock" })
    .click();
  await expect(row.getByText("Blocked")).toBeHidden();
  await logIn(user.page, user.username, PASSWORD);
  await expect(
    user.page.getByText(`Signed in as ${user.username}`),
  ).toBeVisible();
});

test("the content of a deleted account goes to the admin", async ({
  page,
  browser,
}) => {
  const user = await newUser(browser);
  const title = `Smoke of ${user.username}`;
  await createLineup(user.page, { title });
  const { items } = await (
    await user.page.request.get("/api/lineups?mine=true")
  ).json();
  const lineup = `/lineups/${items[0].id}`;
  await openAccounts(page);

  // Before that, the lineup is somebody else's, which an admin can change.
  await page.goto(lineup);
  await expect(
    page.getByText(`This lineup belongs to ${user.username}.`),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Edit" })).toBeVisible();

  await page.goto("/admin");
  await page.getByRole("button", { name: `Delete ${user.username}` }).click();
  const dialog = page.getByRole("alertdialog");
  await expect(dialog).toContainText("1 lineup, 0 sets and 0 strats");
  await dialog.getByRole("button", { name: "Delete account" }).click();
  // While the dialog is open, nothing behind it has a role.
  await expect(dialog).toBeHidden();
  await expect(page.getByRole("listitem", { name: user.username })).toHaveCount(
    0,
  );

  await page.goto(lineup);
  await expect(page.getByRole("heading", { name: title })).toBeVisible();
  await expect(page.getByText("This lineup belongs to")).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Sharing" })).toBeVisible();
  await user.page.goto("/");
  await expect(user.page).toHaveURL(/\/login$/);
});
