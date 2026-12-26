import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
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
let draw: ((points: StratPoint[]) => void) | undefined;
vi.mock("./strat-map", () => ({
  StratMap: ({
    phase,
    highlighted,
    onSelect,
    drawing,
  }: {
    phase: number;
    highlighted?: number;
    onSelect: (slot: number) => void;
    drawing?: { onDraw: typeof draw };
  }) => {
    draw = drawing?.onDraw;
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
const strat = { id: "7", version: 3, editable: true, live: false };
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
    strat: { ...strat, editable: false, owner: "olga" },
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
