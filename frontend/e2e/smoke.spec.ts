import { expect, test } from "@playwright/test";

test("home page renders", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Granata" })).toBeVisible();
});

test("backend is reachable through the /api proxy", async ({ request }) => {
  const health = await request.get("/api/healthz");
  expect(health.ok()).toBe(true);

  const ready = await request.get("/api/readyz");
  expect(ready.ok()).toBe(true);
});
