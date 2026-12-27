import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getStrat = vi.fn();
const getStrats = vi.fn();
vi.mock("@/lib/strats/queries", () => ({
  getStrat: (id: string) => getStrat(id),
  getStrats: (filters: object) => getStrats(filters),
}));
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: async (map: string) => [`lineups of ${map}`],
}));
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("not found");
  },
}));
vi.mock("@/lib/maps", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/lib/maps")>()),
  getMaps: async () => [{ slug: "nuke", name: "Nuke" }],
  getMap: async (slug: string) => ({ slug, name: "Nuke", layers: [] }),
}));
const { stub } = vi.hoisted(() => ({
  stub: (name: string) => (props: Record<string, unknown>) => (
    <p>
      {name} {JSON.stringify(props)}
    </p>
  ),
}));
vi.mock("./strat-form", () => ({ StratForm: stub("form") }));
vi.mock("./strat-filters", () => ({ StratFilters: stub("filters") }));
vi.mock("./strat-view", () => ({ StratView: stub("view") }));
vi.mock("./strat-editor", () => ({ StratEditor: stub("editor") }));
vi.mock("./strat-actions", () => ({
  CopyStrat: stub("copy"),
  DeleteStrat: stub("delete"),
}));

import {
  EditStratContent,
  NewStrat,
  StratContent,
  StratList,
} from "./strat-page-content";

const strat = {
  id: "7",
  map: "nuke",
  side: "ct",
  name: "Ramp",
  description: "",
  phaseCount: 1,
  editable: true,
  version: 3,
};
const params = Promise.resolve({ id: "7" });
const list = async (query = {}) =>
  render(await StratList({ searchParams: Promise.resolve(query) }));

beforeEach(() => {
  getStrat.mockResolvedValue({ strat, plan: "the plan" });
  getStrats.mockResolvedValue([]);
});

it("NewStrat offers the maps", async () => {
  render(await NewStrat());
  expect(screen.getByText(/^form.*Nuke/)).toBeInTheDocument();
});

describe("StratList", () => {
  it("links the strats with their map, side, size and owner", async () => {
    getStrats.mockResolvedValue([
      strat,
      {
        ...strat,
        id: "8",
        side: "t",
        phaseCount: 2,
        owner: "bob",
        live: true,
      },
    ]);
    await list({ map: "nuke" });

    expect(getStrats).toHaveBeenCalledWith({ map: "nuke" });
    const links = screen.getAllByRole("link");
    expect(links.map((l) => l.textContent)).toEqual([
      "RampNuke · CT · 1 phase",
      "RampLiveNuke · T · 2 phases · by bob",
    ]);
    expect(links[1]).toHaveAttribute("href", "/strats/8");
  });

  it("says why there is nothing", async () => {
    const { unmount } = await list();
    expect(screen.getByText("There are no strats yet.")).toBeInTheDocument();
    unmount();
    await list({ side: "t" });
    expect(
      screen.getByText("No strat matches the filters."),
    ).toBeInTheDocument();
  });
});

describe("StratContent", () => {
  it("lets the owner edit the strat", async () => {
    render(await StratContent({ params }));

    expect(getStrat).toHaveBeenCalledWith("7");
    expect(screen.getByRole("heading", { name: "Ramp" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/strats/7/edit",
    );
    expect(screen.getByText(/^view.*the plan/)).toBeInTheDocument();
    expect(screen.queryByText(/^copy/)).toBeNull();
  });

  it("lets everybody else copy it and names the owner and the origin", async () => {
    getStrat.mockResolvedValue({
      strat: {
        ...strat,
        editable: false,
        owner: "bob",
        copiedFrom: "eve",
        description: "Hold ramp.",
      },
      plan: "the plan",
    });
    render(await StratContent({ params }));

    expect(screen.queryByRole("link", { name: "Edit" })).toBeNull();
    expect(screen.getByText(/^copy/)).toHaveTextContent('{"id":"7"}');
    expect(screen.getByText(/by bob/)).toBeInTheDocument();
    expect(screen.getByText("Copied from eve")).toBeInTheDocument();
    expect(screen.getByText("Hold ramp.")).toBeInTheDocument();
  });
});

describe("the strat of somebody else for an admin", () => {
  it("can be changed and copied", async () => {
    getStrat.mockResolvedValue({
      strat: { ...strat, owner: "bob" },
      plan: "the plan",
    });
    const { unmount } = render(await StratContent({ params }));

    expect(screen.getByRole("note")).toHaveTextContent(
      "This strat belongs to bob.",
    );
    expect(screen.getByRole("link", { name: "Edit" })).toBeInTheDocument();
    expect(screen.getByText(/^copy/)).toBeInTheDocument();
    unmount();

    render(await EditStratContent({ params }));
    expect(screen.getByRole("note")).toHaveTextContent("belongs to bob");
    expect(screen.getByText(/^editor/)).toBeInTheDocument();
  });
});

describe("EditStratContent", () => {
  it("offers the lineups of the map", async () => {
    render(await EditStratContent({ params }));

    expect(screen.getByText(/^editor/)).toHaveTextContent("lineups of nuke");
    expect(screen.getByText(/^delete/)).toHaveTextContent("Ramp");
  });

  it("does not exist for the strat of somebody else", async () => {
    getStrat.mockResolvedValue({
      strat: { ...strat, editable: false },
      plan: "the plan",
    });
    await expect(EditStratContent({ params })).rejects.toThrow("not found");
  });
});
