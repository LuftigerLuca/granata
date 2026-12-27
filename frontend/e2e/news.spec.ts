import { expect, test, type Page } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  sql,
  uniqueUsername,
} from "./support";

async function create(page: Page, path: string, data: object) {
  const response = await page.request.post(`/api${path}`, { data });
  expect(response.status()).toBe(201);
  return (await response.json()) as { id: string };
}

test("the start page shows what others have added since the last visit", async ({
  page,
  browser,
}) => {
  const alice = uniqueUsername();
  const bobby = uniqueUsername();
  const other = await (await browser.newContext()).newPage();
  await register(other, bobby, createInvitationCode());
  const old = await create(other, "/sets", {
    map: "mirage",
    name: `Old set of ${bobby}`,
  });

  sql(
    `UPDATE lineup_sets SET created_at = created_at - interval '1 day' WHERE id = '${old.id}'`,
  );

  await register(page, alice, createInvitationCode());
  const news = page.getByRole("region", { name: "New since your last visit" });
  await expect(news).toBeVisible();
  // What was there before the first visit is not new.
  await expect(news).not.toContainText(bobby);

  // Alice comes back after five hours, and in the meantime Bobby was busy. The other tests add
  // content at the same time, so his is dated ahead to stay among the newest entries.
  sql(
    `UPDATE users SET last_active_at = now() - interval '5 hours' WHERE username = '${alice}'`,
  );
  await createLineup(other, { title: "First smoke" });
  await createLineup(other, { title: "Second smoke" });
  await createLineup(other, { title: "Ramp smoke", map: "nuke" });
  const set = await create(other, "/sets", {
    map: "mirage",
    name: "A execute",
  });
  await create(other, "/strats", { map: "mirage", side: "t", name: "A split" });
  for (const table of ["lineups", "lineup_sets", "strats"]) {
    sql(
      `UPDATE ${table} SET created_at = created_at + interval '1 hour'
       WHERE owner_id = (SELECT id FROM users WHERE username = '${bobby}') AND id <> '${old.id}'`,
    );
  }

  const ofBobby = news.getByRole("link").filter({ hasText: `by ${bobby}` });
  const expected = [
    /A split.*Strat · Mirage/,
    /A execute.*Set · Mirage/,
    /Ramp smoke.*Lineup · Nuke/,
    /2 new lineups.*Mirage/,
  ];
  await page.goto("/");
  await expect(ofBobby).toHaveText(expected);

  await page.setViewportSize({ width: 390, height: 844 });
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);

  // The visit goes on: neither the way to an entry and back nor a reload empties the list.
  const entry = ofBobby.filter({ hasText: "A execute" });
  await entry.focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(`/sets/${set.id}`);
  await expect(
    page.getByRole("heading", { level: 1, name: "A execute" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Granata" }).click();
  await expect(ofBobby).toHaveText(expected);
  await page.reload();
  await expect(ofBobby).toHaveText(expected);

  await ofBobby.filter({ hasText: "2 new lineups" }).click();
  await expect(page).toHaveURL("/maps/mirage");

  // Bobby does not see his own content as new.
  sql(
    `UPDATE users SET last_active_at = now() - interval '5 hours' WHERE username = '${bobby}'`,
  );
  await other.goto("/");
  await expect(
    other.getByRole("heading", { name: "New since your last visit" }),
  ).toBeVisible();
  await expect(other.getByRole("main")).not.toContainText(`by ${bobby}`);

  // Dated ahead, it would stay the newest for other tests.
  sql(
    `DELETE FROM strats WHERE owner_id = (SELECT id FROM users WHERE username = '${bobby}')`,
  );
  sql(
    `DELETE FROM lineup_sets WHERE owner_id = (SELECT id FROM users WHERE username = '${bobby}')`,
  );
  sql(
    `DELETE FROM lineups WHERE owner_id = (SELECT id FROM users WHERE username = '${bobby}')`,
  );
  await other.context().close();
});
