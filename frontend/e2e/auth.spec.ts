import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  formError,
  PASSWORD,
  register,
  uniqueUsername,
} from "./support";

test("register, log out and log in again", async ({ page }) => {
  const username = uniqueUsername();
  await register(page, username, createInvitationCode());

  // The session survives a reload.
  await page.reload();
  await expect(page.getByText(`Signed in as ${username}`)).toBeVisible();

  await page.getByRole("button", { name: "Log out" }).click();
  await expect(page).toHaveURL(/\/login$/);

  // Logged out: the protected page sends us back.
  await page.goto("/");
  await expect(page).toHaveURL(/\/login$/);

  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByText(`Signed in as ${username}`)).toBeVisible();
});

test("a wrong password is refused", async ({ page }) => {
  const username = uniqueUsername();
  await register(page, username, createInvitationCode());
  await page.getByRole("button", { name: "Log out" }).click();
  await expect(page).toHaveURL(/\/login$/);

  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill("not the right password");
  await page.getByRole("button", { name: "Log in" }).click();

  await expect(formError(page, "Wrong username or password.")).toBeVisible();
  await expect(page).toHaveURL(/\/login$/);
});

test("an unknown invitation code is refused", async ({ page }) => {
  await page.goto("/register");
  await page.getByLabel("Invitation code").fill("not-a-real-code");
  await page.getByLabel("Username").fill(uniqueUsername());
  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Create account" }).click();

  await expect(
    formError(page, "unknown, expired or already used"),
  ).toBeVisible();
  await expect(page).toHaveURL(/\/register$/);
});

test("a member invites someone else, and the code works only once", async ({
  browser,
  page,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.getByRole("button", { name: "Create invitation" }).click();
  // By role: Next.js keeps the previous page (the registration form) hidden in the DOM.
  const code = await page
    .getByRole("textbox", { name: "Invitation code" })
    .inputValue();
  expect(code).not.toBe("");

  const guest = await (await browser.newContext()).newPage();
  await register(guest, uniqueUsername(), code);
  await guest.getByRole("button", { name: "Log out" }).click();

  await guest.goto("/register");
  await guest.getByLabel("Invitation code").fill(code);
  await guest.getByLabel("Username").fill(uniqueUsername());
  await guest.getByLabel("Password").fill(PASSWORD);
  await guest.getByRole("button", { name: "Create account" }).click();
  await expect(
    formError(guest, "unknown, expired or already used"),
  ).toBeVisible();
  await guest.context().close();
});

test("too many wrong passwords block the login for a while", async ({
  page,
}) => {
  const username = uniqueUsername();
  await register(page, username, createInvitationCode());
  await page.getByRole("button", { name: "Log out" }).click();
  await expect(page).toHaveURL(/\/login$/);
  for (let attempt = 1; attempt <= 5; attempt++) {
    const response = await page.request.post("/api/auth/login", {
      data: { username, password: "not the right password" },
    });
    expect(response.status()).toBe(401);
  }

  await page.getByLabel("Username").fill(username);
  await page.getByLabel("Password").fill(PASSWORD);
  await page.getByRole("button", { name: "Log in" }).click();

  await expect(
    formError(page, "Too many failed attempts. Try again in 15 minutes."),
  ).toBeVisible();
  await expect(page).toHaveURL(/\/login$/);
});
