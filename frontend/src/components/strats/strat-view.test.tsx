import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { StratPhase } from "@/lib/strats/schema";

vi.mock("./strat-map", () => ({
  StratMap: ({
    phase,
    highlighted,
    onSelect,
  }: {
    phase: number;
    highlighted?: number;
    onSelect: (slot: number) => void;
  }) => (
    <button onClick={() => onSelect(2)}>
      map of {phase}, highlights {highlighted ?? "nobody"}
    </button>
  ),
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
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const phase = () => screen.getByRole("region", { name: "Phase" });

describe("StratView", () => {
  it("shows who does what in the first phase", () => {
    render(<StratView map={map} plan={plan} />);

    expect(phase()).toHaveTextContent(
      "Take midBe quiet.1Entryhas the bombPeek window2Player 2Window smokeFlash",
    );
    expect(
      within(phase()).getByRole("link", { name: "Window smoke" }),
    ).toHaveAttribute("href", "/lineups/l1");
    expect(phase()).toHaveTextContent("Expected enemiesAWPEnemy");
  });

  it("goes through the phases", async () => {
    render(<StratView map={map} plan={plan} />);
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
    render(<StratView map={map} plan={plan} />);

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
