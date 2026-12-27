import { act, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Moment } from "@/lib/strats/playback";
import type { LiveSession, StratPhase, StratPoint } from "@/lib/strats/schema";

const router = { refresh: vi.fn() };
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
let shownMoment: Moment | undefined;
let draw: ((points: StratPoint[]) => void) | undefined;
vi.mock("./strat-map", () => ({
  StratMap: ({
    phase,
    highlighted,
    onSelect,
    drawing,
    moment,
  }: {
    phase: number;
    highlighted?: number;
    onSelect: (slot: number) => void;
    drawing?: { onDraw: typeof draw };
    moment?: Moment;
  }) => {
    draw = drawing?.onDraw;
    shownMoment = moment;
    return (
      <button onClick={() => onSelect(2)}>
        map of {phase}, highlights {highlighted ?? "nobody"}
      </button>
    );
  },
}));

import { StratView } from "./strat-view";

const place = { x: 0, y: 0, layer: "default" };
const empty: StratPhase = {
  id: "b",
  name: "",
  note: "",
  moves: [],
  throws: [],
  enemies: [],
  bomb: {},
};
const plan = {
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "" },
  ],
  phases: [
    {
      ...empty,
      id: "a",
      name: "Take mid",
      note: "Be quiet.",
      moves: [{ slot: 1, note: "Peek window", path: [] }],
      throws: [
        {
          id: "t1",
          slot: 2,
          grenadeType: "smoke" as const,
          from: place,
          to: place,
          lineupId: "l1",
          lineupTitle: "Window smoke",
        },
        {
          id: "t2",
          slot: 2,
          grenadeType: "flash" as const,
          from: place,
          to: place,
        },
      ],
      enemies: [
        { id: "e1", position: place, text: "AWP" },
        { id: "e2", position: place, text: "" },
      ],
      bomb: { carrier: 1 },
    },
    empty,
  ],
};
const map = { slug: "mirage", name: "Mirage", layers: [] };
const strat = {
  id: "7",
  name: "Split",
  side: "t" as const,
  version: 3,
  live: false,
};
const props = { strat, map, plan };
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const phase = () => screen.getByRole("region", { name: "Phase" });

beforeEach(() => {
  vi.clearAllMocks();
  live.session = undefined;
});

describe("StratView", () => {
  it("shows who does what in the first phase", () => {
    render(<StratView {...props} />);

    expect(phase()).toHaveTextContent(
      "Take midBe quiet.1Entryhas the bombPeek window2Player 2Window smokeFlash",
    );
    expect(
      within(phase()).getByRole("link", { name: "Window smoke" }),
    ).toHaveAttribute("href", "/lineups/l1");
    expect(phase()).toHaveTextContent("Expected enemiesAWPEnemy");
  });

  it("leads to the print view of what is highlighted", async () => {
    render(<StratView {...props} />);
    await userEvent.click(button("map of 0, highlights nobody"));
    expect(screen.getByRole("link", { name: "Print view" })).toHaveAttribute(
      "href",
      "/strats/7/print?player=2",
    );
  });

  it("goes through the phases", async () => {
    render(<StratView {...props} />);
    expect(button("Previous phase")).toBeDisabled();

    await userEvent.click(button("Next phase"));
    expect(phase()).toHaveTextContent(/^Phase 21Entry2Player 2$/);
    expect(button("2. Phase 2")).toHaveAttribute("aria-current", "step");
    expect(button("Next phase")).toBeDisabled();

    await userEvent.click(button("Previous phase"));
    expect(phase()).toHaveTextContent("Take mid");
    await userEvent.click(button("2. Phase 2"));
    expect(button(/^map of 1/)).toBeInTheDocument();
  });

  it("highlights one player until they are chosen again", async () => {
    render(<StratView {...props} />);

    await userEvent.click(button("Entry"));
    expect(button(/highlights 1/)).toBeInTheDocument();
    expect(phase()).toHaveTextContent("Peek window");
    expect(phase()).not.toHaveTextContent("Window smoke");

    await userEvent.click(button(/^map/));
    expect(button("Player 2")).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(button("Player 2"));
    expect(button(/highlights nobody/)).toBeInTheDocument();
  });
});

describe("a live strat", () => {
  const session: LiveSession = {
    version: 3,
    phase: "b",
    guestsDraw: false,
    viewers: [],
    sketches: [],
  };
  const guest = {
    ...props,
    strat: { ...strat, owner: "olga" },
  };
  const line = [place, place];

  it("follows the phases of the owner until the visitor chooses one", async () => {
    live.session = session;
    const { rerender } = render(<StratView {...guest} />);
    expect(button(/^map of 1/)).toBeInTheDocument();

    await userEvent.click(button("Previous phase"));
    expect(button(/^map of 0/)).toBeInTheDocument();
    expect(live.present).not.toHaveBeenCalled();

    await userEvent.click(button("Follow the phases"));
    expect(button(/^map of 1/)).toBeInTheDocument();
    // A phase that is not saved yet.
    live.session = { ...session, phase: "c" };
    rerender(<StratView {...guest} />);
    expect(button(/^map of 1/)).toBeInTheDocument();
  });

  it("shows the phases of the owner to everybody", async () => {
    live.session = session;
    render(<StratView {...props} />);
    expect(button(/^map of 0/)).toBeInTheDocument();

    await userEvent.click(button("Next phase"));
    expect(live.present).toHaveBeenCalledExactlyOnceWith("b", false);
  });

  it("loads a changed strat again, and stays with what is left of it", () => {
    live.session = { ...session, version: 4 };
    const { rerender } = render(<StratView {...guest} />);
    expect(router.refresh).toHaveBeenCalledTimes(1);

    const changed = { ...plan, phases: plan.phases.slice(0, 1) };
    rerender(
      <StratView
        {...guest}
        strat={{ ...guest.strat, version: 4 }}
        plan={changed}
      />,
    );
    expect(router.refresh).toHaveBeenCalledTimes(1);
    expect(button(/^map of 0/)).toBeInTheDocument();
  });

  it("lets guests draw only when they may", async () => {
    live.session = { ...session, guestsDraw: true };
    const { rerender } = render(<StratView {...guest} />);
    expect(draw).toBeUndefined();
    await userEvent.click(button("Draw for everybody"));
    act(() => draw!(line));
    expect(live.sketch).toHaveBeenCalledWith("b", line);

    live.session = session;
    rerender(<StratView {...guest} />);
    expect(draw).toBeUndefined();
  });

  it("lets the owner always draw", async () => {
    live.session = session;
    render(<StratView {...props} />);
    await userEvent.click(button("Draw for everybody"));
    expect(draw).toBeDefined();
  });
});

describe("the playback", () => {
  const far = { ...place, x: 430 }; // two seconds to run
  const moving = {
    ...plan,
    phases: [
      {
        ...plan.phases[0],
        throws: [],
        moves: [{ slot: 1, note: "", path: [place, far] }],
      },
      { ...empty, moves: [{ slot: 1, note: "", path: [place] }] },
    ],
  };
  const view = { ...props, plan: moving };
  const press = (name: string) => fireEvent.click(button(name));
  /** Lets time pass frame by frame, and React render after each of them. */
  function run(ms: number) {
    for (let passed = 0; passed < ms; passed += 16) {
      act(() => vi.advanceTimersToNextFrame());
    }
  }
  const x = () => shownMoment?.players.get(1)?.path.at(-1)?.x;

  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("is not offered when nothing moves", () => {
    const still = { ...plan, phases: [empty] };
    render(<StratView {...props} plan={still} />);
    expect(screen.queryByRole("group", { name: "Playback" })).toBeNull();
  });

  it("runs through all phases and starts over", () => {
    render(<StratView {...view} />);
    expect(shownMoment).toBeUndefined();
    expect(button("Stop")).toBeDisabled();

    press("Play");
    run(1000);
    expect(x()).toBeGreaterThan(150);
    expect(x()).toBeLessThan(280);
    expect(screen.getByRole("progressbar")).toBeInTheDocument();

    run(2300); // two seconds on the way and one at the end
    expect(button(/^map of 1/)).toBeInTheDocument();
    expect(x()).toBeGreaterThan(300);

    run(4000);
    expect(button("Play")).toBeInTheDocument();
    expect(x()).toBe(0);
    press("Play");
    expect(button(/^map of 0/)).toBeInTheDocument();
    expect(x()).toBe(0);
    run(500);
    expect(x()).toBeGreaterThan(50);
  });

  it("can pause, go on, run faster and stop", () => {
    render(<StratView {...view} />);
    press("Play");
    run(500);
    press("Pause");
    const paused = x()!;
    run(500);
    expect(x()).toBe(paused);

    press("Speed 4x");
    press("Play");
    run(300);
    expect(x()! - paused).toBeGreaterThan(200);

    press("Stop");
    run(500);
    expect(shownMoment).toBeUndefined();
  });

  it("goes on with a phase that the visitor chooses", () => {
    render(<StratView {...view} />);
    press("Play");
    run(500);
    press("2. Phase 2");
    expect(shownMoment).toBeDefined();
    expect(x()).toBe(430);
    press("Pause");
    press("1. Take mid");
    expect(shownMoment).toBeUndefined();
  });

  it("does not jump after the browser was busy", () => {
    let frame: FrameRequestCallback = () => {};
    vi.stubGlobal("requestAnimationFrame", (next: FrameRequestCallback) => {
      frame = next;
      return 1;
    });
    render(<StratView {...view} />);
    press("Play");
    act(() => frame(1000));
    act(() => frame(61_000));
    expect(x()).toBeCloseTo(21.5);
    vi.unstubAllGlobals();
  });

  it("leaves the owner of a live session, and stops when it is followed again", () => {
    live.session = {
      version: 3,
      phase: "a",
      guestsDraw: false,
      viewers: [],
      sketches: [],
    };
    const guest = { ...strat, owner: "olga" };
    render(<StratView {...view} strat={guest} />);
    press("Play");
    expect(button("Follow the phases")).toHaveAttribute(
      "aria-pressed",
      "false",
    );
    run(3300);
    expect(button(/^map of 1/)).toBeInTheDocument();
    press("Follow the phases");
    expect(button(/^map of 0/)).toBeInTheDocument();
    expect(shownMoment).toBeUndefined();
  });
});
