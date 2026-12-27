import { readFile } from "node:fs/promises";
import { expect, test, type Page } from "@playwright/test";
import {
  createInvitationCode,
  createLineup,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

const map = (page: Page) => page.getByRole("application");

/** A place on the radar of the page, given in parts of its size. */
async function place(page: Page, x: number, y: number) {
  const box = (await map(page).boundingBox())!;
  return [box.x + box.width * x, box.y + box.height * y] as const;
}

async function draw(page: Page, ...points: [number, number][]) {
  const [start, ...rest] = points;
  await page.mouse.move(...(await place(page, ...start)));
  await page.mouse.down();
  for (const point of rest) {
    await page.mouse.move(...(await place(page, ...point)), { steps: 5 });
  }
  await page.mouse.up();
}

const saved = (page: Page) =>
  expect(page.getByText("All changes saved")).toBeVisible();

test("a user plans a strat, and somebody else reads and copies it", async ({
  page,
  browser,
}) => {
  const [owner, reader] = [uniqueUsername(), uniqueUsername()];
  await register(page, owner, createInvitationCode());
  const title = `Smoke of ${owner}`;
  await createLineup(page, { title });
  const name = `Strat of ${owner}`;

  await page.getByRole("link", { name: "Strats", exact: true }).click();
  await page
    .getByRole("combobox", { name: "Map", exact: true })
    .selectOption("Mirage");
  await page.getByRole("textbox", { name: "Name" }).fill(name);
  await page.getByRole("button", { name: "Create strat" }).click();
  await expect(page).toHaveURL(/\/strats\/[0-9a-f-]+\/edit$/);

  await page.getByRole("textbox", { name: "Name of the player" }).fill("Entry");
  await page
    .getByRole("textbox", { name: "Task in this phase" })
    .fill("Peek window");
  await page.getByRole("button", { name: "Draw path" }).click();
  await map(page).scrollIntoViewIfNeeded();
  await draw(page, [0.8, 0.4], [0.7, 0.5], [0.5, 0.5]);
  const path = map(page).locator('[data-path="path 1"]');
  await expect(path).toBeVisible();
  // Drawing does not move the map.
  await expect(map(page)).toHaveAttribute("viewBox", "0 0 1024 1024");

  await page.getByRole("button", { name: "Undo" }).click();
  await expect(path).toHaveCount(0);
  await page.getByRole("button", { name: "Redo" }).click();
  await expect(path).toBeVisible();

  await page
    .getByRole("combobox", { name: "Add a lineup" })
    .selectOption(`${title} (Smoke)`);
  await expect(
    page.getByRole("button", { name: `${title} of Entry lands here` }),
  ).toBeVisible();

  // Places can be picked without a mouse.
  await page.getByRole("button", { name: "Add an enemy" }).focus();
  await page.keyboard.press("Enter");
  await expect(map(page)).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await page.keyboard.press("Enter");
  await page.getByRole("textbox", { name: "Text of enemy 1" }).fill("AWP");

  await saved(page);
  await page.reload();
  await expect(path).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Enemy 1: AWP" }),
  ).toBeVisible();
  if (process.env.SHOTS) {
    await page.screenshot({
      path: `${process.env.SHOTS}/editor.png`,
      fullPage: true,
    });
  }

  // Done waits for the changes that are not saved yet.
  await page
    .getByRole("button", { name: "Add a phase after this one" })
    .click();
  await page
    .getByRole("textbox", { name: "Name of the phase" })
    .fill("Execute");
  await page.getByRole("button", { name: "Done" }).click();
  await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
  await expect(page.getByRole("button", { name: "2. Execute" })).toBeVisible();

  const other = await browser.newPage({
    viewport: { width: 390, height: 844 },
  });
  await register(other, reader, createInvitationCode());
  await other.goto("/strats?map=mirage&side=t");
  await other.getByRole("link", { name: new RegExp(name) }).click();
  await expect(other).toHaveURL(/\/strats\/[0-9a-f-]+$/);
  // Next.js keeps the page before in the document, hidden; a role only finds the visible one.
  await expect(other.getByRole("main").getByText(`by ${owner}`)).toBeVisible();
  await expect(other.getByRole("link", { name: "Edit" })).toHaveCount(0);
  await other
    .getByRole("group", { name: "Highlight a player" })
    .getByRole("button", { name: "Entry" })
    .click();
  await expect(other.getByText("Peek window")).toBeVisible();
  await expect(other.getByRole("link", { name: title })).toBeVisible();
  expect(
    await other.evaluate(() => document.documentElement.scrollWidth),
  ).toBeLessThanOrEqual(390);
  if (process.env.SHOTS) {
    await other.screenshot({
      path: `${process.env.SHOTS}/view.png`,
      fullPage: true,
    });
  }

  await other.getByRole("button", { name: "Copy to my strats" }).click();
  await expect(other.getByText(`Copied from ${owner}`)).toBeVisible();
  await other.getByRole("link", { name: "Edit" }).click();
  await other.getByRole("textbox", { name: "Name of the strat" }).fill("Mine");
  await other.getByRole("button", { name: "Done" }).click();
  await expect(other.getByRole("heading", { name: "Mine" })).toBeVisible();
  await other.close();

  await page.reload();
  await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
});

test("a change from another tab is not overwritten", async ({
  page,
  context,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/strats", {
    data: { map: "nuke", side: "ct", name: "Ramp" },
  });
  const { id } = await created.json();
  const second = await context.newPage();
  await page.goto(`/strats/${id}/edit`);
  await second.goto(`/strats/${id}/edit`);

  const name = (tab: Page) =>
    tab.getByRole("textbox", { name: "Name of the strat" });
  await name(page).fill("First");
  await saved(page);
  await name(second).fill("Second");
  const reload = second.getByRole("button", {
    name: "Load the latest version and drop my changes",
  });
  await expect(reload).toBeVisible();
  await expect(name(second)).toHaveValue("Second");

  await reload.click();
  await expect(name(second)).toHaveValue("First");
  await name(second).fill("Third");
  await saved(second);
  await page.reload();
  await expect(name(page)).toHaveValue("Third");
});

test("unsaved changes are not lost without a warning", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/strats", {
    data: { map: "mirage", side: "t", name: "A" },
  });
  await page.goto(`/strats/${(await created.json()).id}/edit`);
  await page.route("**/api/strats/*", (route) => route.abort());
  await page.getByRole("textbox", { name: "Name of the strat" }).fill("B");
  await expect(page.getByText("Not saved")).toBeVisible();

  const questions: string[] = [];
  page.once("dialog", (dialog) => {
    questions.push(dialog.message());
    void dialog.dismiss();
  });
  await page.getByRole("link", { name: "Sets", exact: true }).click();
  await expect.poll(() => questions).toHaveLength(1);
  await expect(page).toHaveURL(/\/edit$/);

  await page.unroute("**/api/strats/*");
  await page.getByRole("link", { name: "Sets", exact: true }).click();
  await expect(page).toHaveURL(/\/sets$/);
});

test("nobody else can change a strat", async ({
  page,
  request,
  playwright,
  baseURL,
}) => {
  await registerViaApi(request);
  const created = await request.post("/api/strats", {
    data: { map: "mirage", side: "t", name: "Mine" },
  });
  const url = `/api/strats/${(await created.json()).id}`;
  const { strat, plan } = await (await request.get(url)).json();

  const other = await playwright.request.newContext({ baseURL });
  await registerViaApi(other);
  expect((await other.get(url)).status()).toBe(200);
  const data = { version: strat.version, name: "X", description: "", plan };
  expect((await other.put(url, { data })).status()).toBe(403);
  expect((await other.delete(url)).status()).toBe(403);
  await other.dispose();

  // The page is streamed, so its status is 200 even when there is nothing to edit.
  await register(page, uniqueUsername(), createInvitationCode());
  await page.goto(`/strats/${strat.id}/edit`);
  await expect(page.getByText("could not be found")).toBeVisible();
  await expect(page.getByRole("button", { name: "Done" })).toHaveCount(0);
});

test("an owner presents a strat live, and a guest follows and draws", async ({
  page,
  browser,
}) => {
  const [owner, reader] = [uniqueUsername(), uniqueUsername()];
  await register(page, owner, createInvitationCode());
  const created = await page.request.post("/api/strats", {
    data: { map: "mirage", side: "t", name: `Live of ${owner}` },
  });
  const { id } = await created.json();
  await page.goto(`/strats/${id}/edit`);
  await page.getByRole("button", { name: "Present live" }).click();
  const panel = page.getByRole("region", { name: "Live session" });
  await expect(panel).toContainText("Nobody is watching yet");

  const guest = await browser.newPage();
  await register(guest, reader, createInvitationCode());
  await guest.goto("/strats?map=mirage");
  const link = guest.getByRole("link", {
    name: new RegExp(`Live of ${owner}`),
  });
  await expect(link.getByText("Live", { exact: true })).toBeVisible();
  await link.click();
  await expect(guest.getByText(`${owner} presents`)).toBeVisible();
  await expect(panel).toContainText(`Watching: ${reader}`);
  const drawButton = guest.getByRole("button", { name: "Draw for everybody" });
  await expect(drawButton).toHaveCount(0);

  // A new phase and its name reach the guest without a reload.
  await page
    .getByRole("button", { name: "Add a phase after this one" })
    .click();
  await page
    .getByRole("textbox", { name: "Name of the phase" })
    .fill("Execute");
  await expect(
    guest.getByRole("heading", { name: "Execute", level: 2 }),
  ).toBeVisible();

  await panel.getByRole("button", { name: "Guests can draw" }).click();
  await drawButton.click();
  await map(guest).scrollIntoViewIfNeeded();
  await draw(guest, [0.3, 0.3], [0.5, 0.4]);
  const line = (tab: Page) => map(tab).locator('[data-path^="sketch"]');
  await expect(line(page)).toHaveCount(1);
  await expect(line(guest)).toHaveCount(1);
  if (process.env.SHOTS) {
    await guest.screenshot({ path: `${process.env.SHOTS}/live-guest.png` });
    await page.screenshot({ path: `${process.env.SHOTS}/live-owner.png` });
  }
  await panel.getByRole("button", { name: "Remove all lines" }).click();
  await expect(line(guest)).toHaveCount(0);

  await panel.getByRole("button", { name: "End the session" }).click();
  await expect(guest.getByText(`${owner} presents`)).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: "Present live" }),
  ).toBeVisible();
  // Nothing that was drawn is in the strat.
  const { plan } = await (await guest.request.get(`/api/strats/${id}`)).json();
  expect(plan.phases[1].moves).toEqual([]);
  await guest.close();
});

test("a live session survives a silence longer than the proxy allows", async ({
  page,
}) => {
  test.setTimeout(70_000);
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/strats", {
    data: { map: "mirage", side: "t", name: "Quiet" },
  });
  const { id } = await created.json();
  let connections = 0;
  page.on("request", (request) => {
    connections += Number(
      request.method() === "GET" && request.url().endsWith(`/${id}/live`),
    );
  });
  await page.goto(`/strats/${id}`);
  await page.getByRole("button", { name: "Present live" }).click();
  await expect(
    page.getByRole("region", { name: "Live session" }),
  ).toBeVisible();
  // Next.js closes a connection after 30 seconds without data.
  await page.waitForTimeout(35_000);
  expect(connections).toBe(1);
  await expect(page.getByText("is interrupted")).toHaveCount(0);
});

test("a strat is played phase by phase", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const created = await page.request.post("/api/strats", {
    data: { map: "mirage", side: "t", name: "Moving" },
  });
  const url = `/api/strats/${(await created.json()).id}`;
  const { strat, plan } = await (await page.request.get(url)).json();
  const at = (x: number, y: number) => ({ x, y, layer: "default" });
  const [phase] = plan.phases;
  const id = () => crypto.randomUUID();
  plan.phases = [
    {
      ...phase,
      moves: [{ slot: 1, note: "", path: [at(-400, -800), at(-1000, -800)] }],
      throws: [
        {
          id: id(),
          slot: 1,
          grenadeType: "smoke",
          from: at(-700, -800),
          to: at(-1200, -600),
        },
      ],
    },
    {
      ...phase,
      id: id(),
      name: "Execute",
      moves: [{ slot: 1, note: "", path: [at(-1000, -1400)] }],
    },
  ];
  const saved = await page.request.put(url, {
    data: { version: strat.version, name: "Moving", description: "", plan },
  });
  expect(saved.status()).toBe(200);

  await page.goto(`/strats/${strat.id}`);
  const grenade = map(page).locator('[data-path^="throw"]');
  await expect(grenade).toHaveCount(1);
  await page.getByRole("button", { name: "Play", exact: true }).click();
  await expect(grenade).toHaveCount(0);
  await expect(map(page).locator('[data-path="route 1"]')).toHaveCount(1);
  await expect(grenade).toHaveCount(1);
  if (process.env.SHOTS) {
    await page.waitForTimeout(700);
    await page.screenshot({
      path: `${process.env.SHOTS}/play.png`,
      fullPage: true,
    });
  }
  // The bar keeps up with the time.
  await page.getByRole("button", { name: "Pause" }).click();
  const bar = page.getByRole("progressbar");
  const value = Number(await bar.getAttribute("aria-valuenow"));
  const drawn = await bar.evaluate((element) => {
    const [track, indicator] = ["track", "indicator"].map(
      (part) =>
        element
          .querySelector(`[data-slot="progress-${part}"]`)!
          .getBoundingClientRect().width,
    );
    return (indicator / track) * 100;
  });
  expect(value).toBeGreaterThan(20);
  expect(Math.abs(drawn - value)).toBeLessThan(2);
  await page.getByRole("button", { name: "Play", exact: true }).click();
  await page.getByRole("button", { name: "Speed 4x" }).click();
  await expect(
    page.getByRole("heading", { name: "Execute", level: 2 }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Play", exact: true }),
  ).toBeVisible();
});

/** Creates a strat of the user on the page with two phases, the first one on both levels of Nuke. */
async function createNukeStrat(page: Page, name: string) {
  const created = await page.request.post("/api/strats", {
    data: { map: "nuke", side: "t", name, description: "Fast and loud." },
  });
  const url = `/api/strats/${(await created.json()).id}`;
  const { strat, plan } = await (await page.request.get(url)).json();
  const at = (x: number, y: number, layer = "default") => ({ x, y, layer });
  const id = () => crypto.randomUUID();
  const [phase] = plan.phases;
  plan.players = [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "Support" },
    { slot: 3, name: "" },
  ];
  plan.phases = [
    {
      ...phase,
      name: "Take ramp",
      note: "Wait for the smoke.",
      moves: [
        {
          slot: 1,
          note: "Clear ramp",
          path: [
            at(-1500, -1000),
            at(0, -1000),
            at(900, -600, "lower"),
            at(600, -500),
          ],
          view: 45,
        },
        { slot: 2, note: "", path: [at(-1600, -1400), at(-400, -1500)] },
      ],
      throws: [
        {
          id: id(),
          slot: 2,
          grenadeType: "smoke",
          from: at(-900, -1450),
          to: at(400, -300),
        },
      ],
      enemies: [{ id: id(), position: at(700, -1100, "lower"), text: "AWP" }],
      bomb: { carrier: 1 },
    },
    {
      ...phase,
      id: id(),
      name: "Plant",
      moves: [{ slot: 3, note: "Watch the back", path: [at(600, -800)] }],
      bomb: { planted: at(600, -700) },
    },
  ];
  const saved = await page.request.put(url, {
    data: {
      version: strat.version,
      name,
      description: "Fast and loud.",
      plan,
    },
  });
  expect(saved.status()).toBe(200);
  return strat.id as string;
}

test("somebody else prints a strat with all phases", async ({
  page,
  browser,
}) => {
  const owner = uniqueUsername();
  await register(page, owner, createInvitationCode());
  const id = await createNukeStrat(page, "Ramp rush");

  const other = await browser.newPage();
  await register(other, uniqueUsername(), createInvitationCode());
  await other.goto(`/strats/${id}`);
  await other.getByRole("link", { name: "Print view" }).focus();
  await other.keyboard.press("Enter");
  await expect(other).toHaveURL(new RegExp(`/strats/${id}/print$`));

  const main = other.getByRole("main");
  await expect(
    main.getByRole("heading", { name: "Ramp rush", level: 1 }),
  ).toBeVisible();
  await expect(main.getByText(`Nuke · T · by ${owner}`)).toBeVisible();
  await expect(main.getByText("Fast and loud.")).toBeVisible();
  await expect(main.getByRole("heading", { level: 2 })).toHaveText([
    "1. Take ramp",
    "2. Plant",
  ]);
  const first = main.getByRole("region", { name: "1. Take ramp" });
  // The first phase leads over both levels, the second stays on one.
  await expect(first.getByRole("img")).toHaveCount(2);
  await expect(
    main.getByRole("region", { name: "2. Plant" }).getByRole("img"),
  ).toHaveCount(1);
  await expect(first).toContainText("Wait for the smoke.");
  await expect(first).toContainText("Clear ramp");
  await expect(first).toContainText("AWP");
  await expect(other.getByRole("navigation")).toHaveCount(0);

  await other.evaluate(() => {
    window.print = () => document.body.setAttribute("data-printed", "");
  });
  await main.getByRole("button", { name: "Print" }).click();
  await expect(other.locator("body")).toHaveAttribute("data-printed");

  await other.emulateMedia({ media: "print" });
  await expect(main.getByRole("button")).toHaveCount(0);
  await expect(main.getByRole("link")).toHaveCount(0);
  await expect(other.locator("body")).toHaveCSS(
    "background-color",
    "rgb(255, 255, 255)",
  );
  if (process.env.SHOTS) {
    await other.pdf({ path: `${process.env.SHOTS}/print.pdf`, format: "A4" });
  }
  await other.emulateMedia({ media: "screen" });
  await other.getByRole("link", { name: "Back to the strat" }).click();
  await expect(other).toHaveURL(new RegExp(`/strats/${id}$`));
  // The paper stays on its page.
  await expect(other.locator("body")).not.toHaveCSS(
    "background-color",
    "rgb(255, 255, 255)",
  );
  await other.close();
});

test("a highlighted player is highlighted on paper, too", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const id = await createNukeStrat(page, "Ramp rush");
  await page.goto(`/strats/${id}`);
  await page
    .getByRole("group", { name: "Highlight a player" })
    .getByRole("button", { name: "Entry" })
    .click();
  await page.getByRole("link", { name: "Print view" }).click();
  await expect(page).toHaveURL(/\/print\?player=1$/);
  const first = page.getByRole("region", { name: "1. Take ramp" });
  await expect(first.getByText("Clear ramp")).toBeVisible();
  await expect(first.getByText("Support")).toHaveCount(0);
  await expect(first.locator('[data-path="path 2"]').first()).toHaveCSS(
    "opacity",
    "0.25",
  );
  await expect(first.locator('[data-path="path 1"]').first()).toHaveCSS(
    "opacity",
    "1",
  );
});

test("a phase is downloaded as an image", async ({ page }) => {
  await register(page, uniqueUsername(), createInvitationCode());
  const id = await createNukeStrat(page, "Rampe: schnell & laut/ä");
  await page.goto(`/strats/${id}`);
  const button = page.getByRole("button", { name: "Download phase as image" });

  /** Downloads the shown phase and returns the file name and the image. */
  async function download() {
    const waiting = page.waitForEvent("download");
    await button.click();
    const file = await waiting;
    const path = await file.path();
    if (process.env.SHOTS) {
      await file.saveAs(`${process.env.SHOTS}/${file.suggestedFilename()}`);
    }
    return { name: file.suggestedFilename(), data: await readFile(path) };
  }

  const both = await download();
  expect(both.name).toBe("rampe-schnell-laut-a-phase-1-take-ramp.png");
  // The size is in the header of a PNG.
  expect(both.data.subarray(1, 4).toString()).toBe("PNG");
  expect(both.data.readUInt32BE(16)).toBe(1600);
  expect(both.data.readUInt32BE(20)).toBe(1024);

  await page.getByRole("button", { name: "Next phase" }).click();
  const plant = await download();
  expect(plant.name).toBe("rampe-schnell-laut-a-phase-2-plant.png");

  // The zoom of the map does not matter, a highlighted player does.
  await page.getByRole("button", { name: "Zoom in" }).click();
  expect((await download()).data.equals(plant.data)).toBe(true);
  await page
    .getByRole("group", { name: "Highlight a player" })
    .getByRole("button", { name: "Entry" })
    .click();
  expect((await download()).data.equals(plant.data)).toBe(false);

  await page.route("**/radar/*.png", (route) => route.abort());
  await page.reload();
  await button.click();
  await expect(
    page.getByRole("alert").filter({ hasText: "could not be created" }),
  ).toBeVisible();
});
