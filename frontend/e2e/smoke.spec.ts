import { expect, test } from "@playwright/test";

test("visitors without a session are sent to the login page", async ({
  page,
}) => {
  await page.goto("/");

  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByText("Log in to your account.")).toBeVisible();
});

test("backend is reachable through the /api proxy", async ({ request }) => {
  const health = await request.get("/api/healthz");
  expect(health.ok()).toBe(true);

  const ready = await request.get("/api/readyz");
  expect(ready.ok()).toBe(true);
});

test("the icons are there without a login", async ({ request }) => {
  const html = await (await request.get("/login")).text();
  const icons = [
    ...html.matchAll(/<link rel="(?:apple-touch-)?icon" href="([^"]+)"/g),
  ].map(([, href]) => href);
  expect(icons).toHaveLength(3);
  for (const href of icons) {
    const response = await request.get(href, { maxRedirects: 0 });
    expect(response.status(), href).toBe(200);
    expect(response.headers()["content-type"]).toMatch(/^image\//);
  }
});
