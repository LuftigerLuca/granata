import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { Lineup } from "@/lib/lineups/schema";
import type { SaveOutcome } from "@/lib/strats/autosave";
import type {
  LiveSession,
  Strat,
  StratDraft,
  StratPlan,
} from "@/lib/strats/schema";

const save = vi.fn<(draft: StratDraft) => Promise<SaveOutcome>>();
vi.mock("@/lib/strats/save", () => ({ createStratSaver: () => save }));
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("next/navigation", () => ({ useRouter: () => router }));

const live = {
  session: undefined as LiveSession | undefined,
  lost: false,
  error: null,
  present: vi.fn(),
  end: vi.fn(),
  sketch: vi.fn(),
  clear: vi.fn(),
};
vi.mock("./use-live", () => ({ useLive: () => live }));

import { StratEditor } from "./strat-editor";

const layer = (slug: string, name: string): MapLayer => ({
  id: slug,
  slug,
  name,
  position: 1,
  radar: {
    imagePath: `/${slug}.png`,
    width: 1024,
    height: 1024,
    originX: 0,
    originY: 0,
    scale: 1,
  },
});
const upper = layer("default", "Upper");
const mirage = { slug: "mirage", name: "Mirage", layers: [upper] };
const nuke = {
  slug: "nuke",
  name: "Nuke",
  layers: [upper, layer("lower", "Lower")],
};
const at = (x: number, y: number, on = "default") => ({ x, y: -y, layer: on });

const lineup = (id: string, extra: Partial<Lineup> = {}) =>
  ({
    id,
    title: `Lineup ${id}`,
    side: "t",
    grenadeType: "smoke",
    throw: { x: 10, y: -10 },
    throwLayer: "default",
    target: { x: 20, y: -20 },
    targetLayer: "default",
    ...extra,
  }) as Lineup;
const library = [
  lineup("l1"),
  lineup("l2", { side: "ct", owner: "bob" }),
  lineup("l3", { grenadeType: "flash" }),
];

const strat = {
  id: "7",
  map: "mirage",
  side: "ct",
  name: "A execute",
  description: "",
  version: 1,
} as Strat;

function planWith(phases = 1): StratPlan {
  return {
    players: [
      { slot: 1, name: "Entry" },
      { slot: 2, name: "" },
    ],
    phases: Array.from({ length: phases }, (_, i) => ({
      id: `p${i + 1}`,
      name: "",
      note: "",
      moves: [],
      throws: [],
      enemies: [],
      bomb: {},
    })),
  };
}

function setup(props: Partial<Parameters<typeof StratEditor>[0]> = {}) {
  return render(
    <>
      <StratEditor
        strat={strat}
        plan={planWith()}
        map={mirage}
        library={library}
        {...props}
      />
      <a href="https://granata.test/maps?x=1">Elsewhere</a>
      <a href="/other" target="_blank">
        New tab
      </a>
    </>,
  );
}

const button = (name: string | RegExp) => screen.getByRole("button", { name });
const click = (name: string | RegExp) => fireEvent.click(button(name));
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const svg = () => screen.getByRole("application");
const clickMap = (x: number, y: number) =>
  fireEvent.click(svg(), { clientX: x, clientY: y });
const todo = () => screen.getByRole("status", { name: "What to do" });
const status = () => screen.getAllByRole("status")[0];

function draw(...points: [number, number][]) {
  const [[startX, startY], ...rest] = points;
  fireEvent.pointerDown(svg(), {
    pointerId: 1,
    clientX: startX,
    clientY: startY,
  });
  for (const [clientX, clientY] of rest) {
    fireEvent.pointerMove(svg(), { pointerId: 1, clientX, clientY });
  }
  fireEvent.pointerUp(svg(), { pointerId: 1 });
  // The browser sends a click after every stroke.
  fireEvent.click(svg());
}

/** Lets the pause before saving pass and returns what was saved last. */
async function saved() {
  await act(() => vi.advanceTimersByTimeAsync(1000));
  return save.mock.lastCall![0];
}
const savedPhase = async (index = 0) => (await saved()).plan.phases[index];

beforeEach(() => {
  vi.clearAllMocks();
  live.session = undefined;
  vi.useFakeTimers();
  save.mockResolvedValue({ ok: true });
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue({
    left: 0,
    top: 0,
    width: 1024,
    height: 1024,
  } as DOMRect);
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe("paths", () => {
  it("draws the path of a player and replaces it", async () => {
    setup();
    click("Draw path");
    expect(todo()).toHaveTextContent("Draw the path of Entry");
    draw([100, 100], [200, 100], [300, 100]);

    expect((await savedPhase()).moves).toEqual([
      { slot: 1, note: "", path: [at(100, 100), at(300, 100)] },
    ]);

    draw([500, 500], [600, 500]);
    expect((await savedPhase()).moves[0].path).toEqual([
      at(500, 500),
      at(600, 500),
    ]);

    click("Remove path");
    expect((await savedPhase()).moves[0].path).toEqual([]);
  });

  it("places a player with a click and goes on in the next phase", async () => {
    setup({ plan: planWith(2) });
    click("Draw path");
    clickMap(100, 100);
    click("2. Phase 2");
    // Still drawing; the line starts where the player stands.
    draw([110, 100], [400, 100]);
    click("Player 2");
    clickMap(700, 700);

    const { phases } = (await saved()).plan;
    expect(phases[0].moves[0].path).toEqual([at(100, 100)]);
    expect(phases[1].moves.map((m) => m.path)).toEqual([
      [at(400, 100)],
      [at(700, 700)],
    ]);
  });

  it("leads to another level", async () => {
    setup({ map: nuke });
    expect(screen.queryByRole("button", { name: "Continue path" })).toBeNull();
    click("Draw path");
    draw([100, 100], [200, 100]);
    click("Continue path");
    expect(todo()).toHaveTextContent("Draw how Entry goes on");
    fireEvent.click(screen.getByRole("tab", { name: "Lower" }));
    draw([200, 110], [200, 300]);

    expect((await savedPhase()).moves[0].path).toEqual([
      at(100, 100),
      at(200, 100),
      at(200, 110, "lower"),
      at(200, 300, "lower"),
    ]);
  });

  it("sets and removes the view", async () => {
    setup();
    expect(button("Set view")).toBeDisabled();
    click("Draw path");
    clickMap(100, 100);
    click("Set view");
    expect(todo()).toHaveTextContent("Click where Entry looks.");
    clickMap(100, 50);

    expect((await savedPhase()).moves[0].view).toBe(90);
    expect(button("Set view")).toHaveAttribute("aria-pressed", "false");
    click("Remove view");
    expect((await savedPhase()).moves[0].view).toBeUndefined();
  });

  it("sets no view for a player who is gone after an undo", () => {
    setup();
    click("Draw path");
    clickMap(100, 100);
    click("Set view");
    click("Undo");
    clickMap(100, 50);
    expect(button("Undo")).toBeDisabled();
  });
});

describe("grenades", () => {
  it("are thrown from one place to another", async () => {
    setup();
    click("Flash");
    expect(todo()).toHaveTextContent("Click where Entry throws from.");
    clickMap(100, 100);
    expect(todo()).toHaveTextContent("Click where the grenade lands.");
    clickMap(200, 200);

    expect((await savedPhase()).throws).toEqual([
      {
        id: expect.any(String),
        slot: 1,
        grenadeType: "flash",
        from: at(100, 100),
        to: at(200, 200),
      },
    ]);
  });

  it("can switch the type or stop before the throw", () => {
    setup();
    click("Flash");
    click("Smoke");
    expect(button("Flash")).toHaveAttribute("aria-pressed", "false");
    expect(button("Smoke")).toHaveAttribute("aria-pressed", "true");
    click("Smoke");
    expect(todo()).toHaveTextContent("Choose a player");
    clickMap(100, 100);
    expect(button("Undo")).toBeDisabled();

    click("Smoke");
    fireEvent.keyDown(svg(), { key: "Escape" });
    expect(todo()).toHaveTextContent("Choose a player");
  });

  it("come from lineups, those of the own side first", async () => {
    setup();
    const picker = screen.getByLabelText("Add a lineup");
    expect(
      within(picker)
        .getAllByRole("group")
        .map((g) => g.getAttribute("label")),
    ).toEqual(["CT", "T"]);
    expect(picker).toHaveTextContent("Lineup l2 (Smoke, by bob)");

    type("Add a lineup", "");
    type("Add a lineup", "l2");
    expect((await savedPhase()).throws[0]).toMatchObject({
      slot: 1,
      lineupId: "l2",
      from: at(10, 10),
      to: at(20, 20),
    });
    expect(
      screen.getByRole("link", { name: "Open Lineup l2 in a new tab" }),
    ).toHaveAttribute("href", "/lineups/l2");
  });

  it("can be replaced by a lineup and back", async () => {
    setup();
    click("Smoke");
    clickMap(100, 100);
    clickMap(200, 200);
    const label = "Lineup of grenade 1, Smoke";
    // Only lineups of the same grenade fit.
    expect(screen.getByLabelText(label)).not.toHaveTextContent("Lineup l3");

    type(label, "l1");
    expect((await savedPhase()).throws[0]).toMatchObject({
      lineupId: "l1",
      lineupTitle: "Lineup l1",
      from: at(10, 10),
    });
    type(label, "");
    const [free] = (await savedPhase()).throws;
    expect(free.lineupId).toBeUndefined();
    expect(free.from).toEqual(at(10, 10));

    click("Remove grenade 1");
    expect((await savedPhase()).throws).toEqual([]);
  });

  it("are limited", () => {
    setup();
    for (let i = 0; i < 10; i++) {
      type("Add a lineup", "l1");
    }
    expect(button("Smoke")).toBeDisabled();
    expect(screen.getByLabelText("Add a lineup")).toBeDisabled();
    expect(screen.getByText(/can throw 10 grenades/)).toBeInTheDocument();
  });

  it("say when there are no lineups", () => {
    setup({ library: [] });
    expect(screen.getByLabelText("Add a lineup")).toBeDisabled();
    expect(
      screen.getByText("There are no lineups on this map yet"),
    ).toBeInTheDocument();
  });
});

describe("the phase", () => {
  it("has a name, a note, enemies and the bomb", async () => {
    setup();
    type("Name of the phase", "Execute");
    type("Note for the team", "Fast");
    type("Bomb carrier", "slot 2");
    click("Add an enemy");
    expect(todo()).toHaveTextContent("Click where you expect an enemy.");
    clickMap(300, 300);
    type("Text of enemy 1", "AWP");
    click("Plant the bomb");
    expect(todo()).toHaveTextContent("Click where the bomb is planted.");
    clickMap(400, 400);

    expect(await savedPhase()).toMatchObject({
      name: "Execute",
      note: "Fast",
      enemies: [{ position: at(300, 300), text: "AWP" }],
      bomb: { carrier: 2, planted: at(400, 400) },
    });

    type("Bomb carrier", "");
    click("Remove enemy 1");
    click("Remove the planted bomb");
    expect(await savedPhase()).toMatchObject({ enemies: [], bomb: {} });
  });

  it("can be added, sorted and deleted", async () => {
    setup();
    const names = () =>
      within(screen.getByRole("list", { name: "Phases" }))
        .getAllByRole("button")
        .map((b) => b.textContent);
    type("Name of the phase", "A");
    expect(button("Delete this phase")).toBeDisabled();
    click("Add a phase after this one");
    type("Name of the phase", "B");
    expect(names()).toEqual(["1. A", "2. B"]);

    click("Move this phase forward");
    expect(names()).toEqual(["1. B", "2. A"]);
    expect(button("1. B")).toHaveAttribute("aria-current", "step");
    click("Move this phase back");
    expect(names()).toEqual(["1. A", "2. B"]);

    click("Add an enemy");
    click("Delete this phase");
    expect(names()).toEqual(["1. A"]);
    // The enemy was meant for the phase before.
    expect(todo()).toHaveTextContent("Choose a player");
    expect((await saved()).plan.phases).toHaveLength(1);
  });
});

describe("players", () => {
  it("are renamed, get a task, and are added and removed", async () => {
    setup();
    type("Name of the player", "AWP");
    type("Task in this phase", "Hold mid");
    click("Add a player");
    click("Player 3");
    click("Remove Player 3 from the strat");
    const { plan } = await saved();
    expect(plan.players).toEqual([
      { slot: 1, name: "AWP" },
      { slot: 2, name: "" },
    ]);
    expect(plan.phases[0].moves).toEqual([
      { slot: 1, note: "Hold mid", path: [] },
    ]);
  });

  it("can all be removed, and enemies can still be placed", async () => {
    setup();
    click("Draw path");
    click("Remove Entry from the strat");
    click("Remove Player 2 from the strat");
    expect(todo()).toHaveTextContent("Choose a player");
    clickMap(10, 10);
    click("Add an enemy");
    clickMap(300, 300);

    const { plan } = await saved();
    expect(plan.players).toEqual([]);
    expect(plan.phases[0].moves).toEqual([]);
    expect(plan.phases[0].enemies).toHaveLength(1);
  });

  it("are chosen on the map", () => {
    setup();
    click("Player 2");
    click("Draw path");
    clickMap(100, 100);
    click("Entry");
    fireEvent.keyDown(svg(), { key: "Escape" });
    fireEvent.click(svg().querySelector('[data-marker="player 2"]') as Element);
    const choice = screen.getByRole("group", { name: "Choose a player" });
    expect(
      within(choice).getByRole("button", { name: "Player 2" }),
    ).toHaveAttribute("aria-pressed", "true");
  });
});

describe("undo and redo", () => {
  it("go back and forth with buttons and keys", async () => {
    setup();
    type("Name of the strat", "B");
    type("Name of the strat", "B execute");
    type("Description", "Slow");
    const name = () => screen.getByLabelText("Name of the strat");

    click("Undo");
    expect(screen.getByLabelText("Description")).toHaveValue("");
    fireEvent.keyDown(svg(), { key: "z", ctrlKey: true });
    expect(name()).toHaveValue("A execute");
    fireEvent.keyDown(svg(), { key: "z", ctrlKey: true }); // nothing left
    fireEvent.keyDown(svg(), { key: "Z", metaKey: true, shiftKey: true });
    expect(name()).toHaveValue("B execute");
    fireEvent.keyDown(svg(), { key: "y", ctrlKey: true });
    expect((await saved()).description).toBe("Slow");
    click("Undo");
    click("Redo");
    expect(screen.getByLabelText("Description")).toHaveValue("Slow");
  });

  it("leave text fields and other keys alone", () => {
    setup();
    type("Name of the strat", "B");
    const name = screen.getByLabelText("Name of the strat");
    fireEvent.keyDown(name, { key: "z", ctrlKey: true });
    fireEvent.keyDown(svg(), { key: "z" });
    fireEvent.keyDown(svg(), { key: "s", ctrlKey: true });
    expect(name).toHaveValue("B");
  });

  it("take a dragged marker back in one step", async () => {
    setup();
    click("Add an enemy");
    clickMap(300, 300);
    const enemy = button("Enemy 1");
    const move = (clientX: number) =>
      fireEvent.pointerMove(enemy, { pointerId: 1, clientX, clientY: 300 });
    fireEvent.pointerDown(enemy, { pointerId: 1, clientX: 300, clientY: 300 });
    move(350);
    move(400);
    fireEvent.pointerUp(enemy, { pointerId: 1 });
    expect((await savedPhase()).enemies[0].position).toEqual(at(400, 300));

    click("Undo");
    expect((await savedPhase()).enemies[0].position).toEqual(at(300, 300));
  });
});

describe("a live session", () => {
  const session: LiveSession = {
    version: 1,
    phase: "p1",
    guestsDraw: true,
    viewers: [],
    sketches: [],
  };

  it("shows the phase of the editor, also a new one", async () => {
    live.session = session;
    setup({ plan: planWith(2) });
    click("2. Phase 2");
    expect(live.present).toHaveBeenLastCalledWith("p2", true);

    click("Add a phase after this one");
    const { phases } = (await saved()).plan;
    expect(live.present).toHaveBeenLastCalledWith(phases[2].id, true);
  });

  it("draws lines that are not part of the strat", () => {
    live.session = session;
    const { rerender } = setup({ plan: planWith(2) });
    click("Draw for everybody");
    expect(todo()).toHaveTextContent("Draw a line that everybody");
    draw([100, 100], [200, 100]);
    expect(live.sketch).toHaveBeenLastCalledWith("p1", [
      at(100, 100),
      at(200, 100),
    ]);
    clickMap(50, 50);
    expect(live.sketch).toHaveBeenCalledTimes(1);

    click("2. Phase 2");
    draw([100, 100], [200, 100]);
    expect(live.sketch.mock.lastCall![0]).toBe("p2");
    expect(button("Undo")).toBeDisabled();

    live.session = undefined;
    rerender(
      <StratEditor
        strat={strat}
        plan={planWith(2)}
        map={mirage}
        library={library}
      />,
    );
    expect(todo()).toHaveTextContent("Choose a player");
  });
});

describe("saving", () => {
  const elsewhere = () => screen.getByRole("link", { name: "Elsewhere" });
  const failure = { ok: false, message: "no luck" } as const;

  it("shows its status", async () => {
    setup();
    expect(status()).toHaveTextContent("All changes saved");
    type("Name of the strat", "B");
    expect(status()).toHaveTextContent("Saving…");
    await saved();
    expect(status()).toHaveTextContent("All changes saved");
  });

  it("keeps the changes when it fails and tries again", async () => {
    save.mockResolvedValueOnce(failure);
    setup();
    type("Name of the strat", "B");
    await saved();
    expect(status()).toHaveTextContent("Not saved");
    expect(screen.getByRole("alert")).toHaveTextContent("no luck");
    expect(screen.getByLabelText("Name of the strat")).toHaveValue("B");

    await act(async () => click("Try again"));
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("offers to load a version from another tab", async () => {
    save.mockResolvedValueOnce({ ...failure, outdated: true });
    setup();
    type("Name of the strat", "B");
    await saved();
    click(/^Load the latest version/);
    expect(router.refresh).toHaveBeenCalled();
  });

  it("saves before it is done", async () => {
    setup();
    type("Name of the strat", "B");
    await act(async () => click("Done"));
    expect(save).toHaveBeenCalledTimes(1);
    expect(router.push).toHaveBeenCalledWith("/strats/7");
    expect(router.refresh).toHaveBeenCalled();
  });

  it("asks before it gives up changes", async () => {
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
    save.mockResolvedValue(failure);
    setup();
    type("Name of the strat", "B");

    await act(async () => click("Done"));
    await act(async () => fireEvent.click(elsewhere()));
    expect(confirm).toHaveBeenCalledTimes(2);
    expect(router.push).not.toHaveBeenCalled();

    confirm.mockReturnValue(true);
    await act(async () => fireEvent.click(elsewhere()));
    expect(router.push).toHaveBeenCalledWith("/maps?x=1");
  });

  it("lets a link wait until everything is saved", async () => {
    setup();
    type("Name of the strat", "B");
    let allowed = true;
    await act(async () => {
      allowed = fireEvent.click(elsewhere());
    });
    expect(allowed).toBe(false);
    expect(save).toHaveBeenCalledTimes(1);
    expect(router.push).toHaveBeenCalledWith("/maps?x=1");
  });

  it("does not hold back links that lose nothing", () => {
    setup();
    const follow = (link: Element, init = {}) => {
      // jsdom cannot navigate.
      const stop = vi.fn((event: Event) => event.preventDefault());
      window.addEventListener("click", stop, { once: true });
      fireEvent.click(link, init);
      expect(stop).toHaveBeenCalled();
    };
    follow(elsewhere());
    type("Name of the strat", "B");
    follow(elsewhere(), { ctrlKey: true });
    follow(screen.getByRole("link", { name: "New tab" }));
    expect(router.push).not.toHaveBeenCalled();
  });

  it("asks before the page is closed with unsaved changes", async () => {
    setup();
    const close = () =>
      window.dispatchEvent(new Event("beforeunload", { cancelable: true }));
    expect(close()).toBe(true);
    type("Name of the strat", "B");
    expect(close()).toBe(false);
    await saved();
    expect(close()).toBe(true);
  });

  it("saves what is left when the editor goes away", async () => {
    const { unmount } = setup();
    type("Name of the strat", "B");
    unmount();
    await vi.advanceTimersByTimeAsync(0);
    expect(save.mock.lastCall![0].name).toBe("B");
  });
});
