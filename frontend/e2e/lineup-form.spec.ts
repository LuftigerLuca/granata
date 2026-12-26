import { expect, test } from "@playwright/test";
import { createInvitationCode, register, uniqueUsername } from "./support";

test.use({ viewport: { width: 1280, height: 1000 } });

test("a user creates a lineup on the map and edits it", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/maps/mirage?mine=1");
  await page.getByRole("link", { name: "New lineup" }).click();
  await expect(
    page.getByRole("heading", { name: "New lineup on Mirage" }),
  ).toBeVisible();

  // Both positions with a click each; the form moves on to the target by itself.
  const svg = page.getByRole("application", { name: "Mirage radar" });
  const box = (await svg.boundingBox())!;
  await svg.click({ position: { x: box.width / 2, y: box.height / 2 } });
  await svg.click({ position: { x: box.width / 4, y: box.height / 4 } });
  const throwX = page
    .getByRole("group", { name: "Throw position" })
    .getByRole("textbox", { name: "X" });
  const targetX = page
    .getByRole("group", { name: "Target", exact: true })
    .getByRole("textbox", { name: "X" });
  // Mirage: x = -3230 + 512 * 5 = -670 and -3230 + 256 * 5 = -1950
  expect(Math.abs(Number(await throwX.inputValue()) - -670)).toBeLessThan(15);
  expect(Math.abs(Number(await targetX.inputValue()) - -1950)).toBeLessThan(15);

  // Drag the target by an eighth of the map, which is 128 pixels or 640 units.
  const start = {
    x: box.x + box.width / 4,
    y: box.y + box.height / 4,
  };
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(start.x + box.width / 8, start.y, { steps: 8 });
  await page.mouse.up();
  const dragged = await targetX.inputValue();
  expect(Math.abs(Number(dragged) - -1310)).toBeLessThan(15);

  await page.getByRole("textbox", { name: "Title" }).fill("Window smoke");
  await page
    .getByRole("combobox", { name: "Technique" })
    .selectOption("Jump throw");
  await page.getByRole("textbox", { name: "Pitch" }).fill("-12.5");
  await page.getByRole("textbox", { name: "Yaw" }).fill("90");
  await page.getByRole("textbox", { name: "Tags" }).fill("Mid, retake");
  await page.getByRole("button", { name: "Create lineup" }).click();

  // The lineup continues on its own page, and the map lists it.
  await expect(page).toHaveURL(/\/lineups\/[0-9a-f-]+\/edit$/);
  await page.goto("/maps/mirage?mine=1");
  await page.getByRole("link", { name: "Window smoke" }).click();
  await page.getByRole("link", { name: "Edit" }).click();
  const title = page.getByRole("textbox", { name: "Title" });
  await expect(title).toHaveValue("Window smoke");
  await expect(targetX).toHaveValue(dragged);
  await expect(page.getByRole("textbox", { name: "Tags" })).toHaveValue(
    "mid, retake",
  );

  await title.fill("Window smoke v2");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page).toHaveURL(/\/lineups\/[0-9a-f-]+$/);
  await expect(
    page.getByRole("heading", { name: "Window smoke v2" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Mirage" }).click();
  await page.getByRole("button", { name: "Only mine" }).click();
  await expect(page).toHaveURL(/\?mine=1$/);
  await expect(
    page.getByRole("link", { name: "Window smoke v2" }),
  ).toBeVisible();

  // A second new lineup does not start with the values of the first.
  await page.getByRole("link", { name: "New lineup" }).click();
  await expect(page.getByRole("textbox", { name: "Title" })).toHaveValue("");
});

test("an unknown lineup is not found", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto("/lineups/not-a-uuid/edit");
  await expect(page.getByText("This page could not be found.")).toBeVisible();
});
