import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

const getStrat = vi.fn();
const getMap = vi.fn();
vi.mock("@/lib/strats/queries", () => ({
  getStrat: (id: string) => getStrat(id),
}));
vi.mock("@/lib/maps", () => ({ getMap: (slug: string) => getMap(slug) }));

import { StratPrintContent } from "./strat-print-content";

const layer = (slug: string, name: string) => ({
  id: slug,
  slug,
  name,
  position: 1,
  radar: { imagePath: `/${slug}.png`, originX: 0, originY: 0, scale: 1 },
});
const at = (on: string) => ({ x: 1, y: 1, layer: on });
const empty = { note: "", moves: [], throws: [], enemies: [], bomb: {} };
const plan = {
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "" },
  ],
  phases: [
    {
      ...empty,
      id: "a",
      name: "Take ramp",
      note: "Be quiet.",
      moves: [
        { slot: 1, note: "Peek", path: [at("default"), at("lower")] },
        { slot: 2, note: "Hold", path: [] },
      ],
      enemies: [{ id: "e", position: at("lower"), text: "AWP" }],
    },
    { ...empty, id: "b", name: "" },
  ],
};
const strat = { id: "7", map: "nuke", side: "ct", name: "Ramp" };
const show = async (query = {}) =>
  render(
    await StratPrintContent({
      params: Promise.resolve({ id: "7" }),
      searchParams: Promise.resolve(query),
    }),
  );
const phase = (name: string) => screen.getByRole("region", { name });

beforeEach(() => {
  getStrat.mockResolvedValue({ strat, plan });
  getMap.mockResolvedValue({
    slug: "nuke",
    name: "Nuke",
    layers: [layer("default", "Upper"), layer("lower", "Lower")],
  });
});

it("shows all phases in their order with maps and tasks", async () => {
  getStrat.mockResolvedValue({
    strat: { ...strat, owner: "bob", description: "Fast." },
    plan,
  });
  await show();

  expect(getStrat).toHaveBeenCalledWith("7");
  expect(getMap).toHaveBeenCalledWith("nuke");
  expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Ramp");
  expect(screen.getByText(/by bob/)).toHaveTextContent("Nuke · CT · by bob");
  expect(screen.getByText("Fast.")).toBeInTheDocument();
  expect(
    screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent),
  ).toEqual(["1. Take ramp", "2. Phase 2"]);
  const first = phase("1. Take ramp");
  expect(within(first).getAllByRole("img")).toHaveLength(2);
  expect(first).toHaveTextContent(
    "Be quiet.1EntryPeek2Player 2HoldExpected enemiesAWP",
  );
  // Entry is still on the lower level.
  expect(within(phase("2. Phase 2")).getAllByRole("img")).toHaveLength(1);
  expect(phase("2. Phase 2")).toHaveTextContent("Lower");
});

it("shows only the tasks of the highlighted player", async () => {
  await show({ player: "2" });
  const first = phase("1. Take ramp");
  expect(first).toHaveTextContent("Hold");
  expect(first).not.toHaveTextContent("Peek");
  const players = screen.getByRole("list", { name: "Players" });
  expect(within(players).getByText("Player 2").parentElement).toHaveClass(
    "font-bold",
  );
  expect(within(players).getByText("Entry").parentElement).not.toHaveClass(
    "font-bold",
  );
});

it("ignores a player who is not in the strat", async () => {
  await show({ player: "9" });
  expect(phase("1. Take ramp")).toHaveTextContent(/Peek.*Hold/);
});

it("has the texts also without a radar", async () => {
  getMap.mockResolvedValue({
    slug: "mirage",
    name: "Mirage",
    layers: [{ ...layer("default", "Default"), radar: undefined }],
  });
  await show();
  expect(screen.queryByRole("img")).toBeNull();
  expect(phase("1. Take ramp")).toHaveTextContent("Peek");
});

it("prints and leads back", async () => {
  const print = vi.fn();
  vi.stubGlobal("print", print);
  await show();
  await userEvent.click(screen.getByRole("button", { name: "Print" }));
  expect(print).toHaveBeenCalledOnce();
  expect(
    screen.getByRole("link", { name: "Back to the strat" }),
  ).toHaveAttribute("href", "/strats/7");
  vi.unstubAllGlobals();
});
