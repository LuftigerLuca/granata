import { render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getProgressSummary = vi.fn();
const getSets = vi.fn();
vi.mock("@/lib/progress/queries", () => ({
  getProgressSummary: () => getProgressSummary(),
}));
vi.mock("@/lib/sets/queries", () => ({ getSets: () => getSets() }));
vi.mock("@/lib/maps", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/lib/maps")>()),
  getMaps: async () => [{ slug: "nuke", name: "Nuke" }],
}));
vi.mock("@/components/auth/invite-button", () => ({
  InviteButton: () => <button>invite</button>,
}));

import { HomeContent } from "./home-content";

const link = (name: string) => screen.getByRole("link", { name });

beforeEach(() => {
  getProgressSummary.mockResolvedValue([
    {
      map: "nuke",
      grenadeType: "smoke",
      new: 1,
      learning: 2,
      known: 3,
      due: 2,
    },
    { map: "mirage", grenadeType: "he", new: 1, learning: 0, known: 1, due: 0 },
  ]);
  getSets.mockResolvedValue([]);
});

describe("HomeContent", () => {
  it("shows what is due and how far the visitor is", async () => {
    render(await HomeContent());

    expect(link("Practice 2 due lineups")).toHaveAttribute("href", "/practice");
    expect(screen.getByText("4 of 8 lineups known")).toBeInTheDocument();
    const bar = screen.getByRole("progressbar", { name: "Known lineups" });
    expect(bar).toHaveAttribute("aria-valuenow", "4");
    expect(bar).toHaveAttribute("aria-valuemax", "8");
    expect(
      screen.getAllByRole("definition").map((count) => count.textContent),
    ).toEqual(["2", "2", "4"]);
    expect(link("Progress on each map")).toHaveAttribute("href", "/progress");
    expect(screen.queryByText(/Set the status/)).toBeNull();
    expect(screen.queryByRole("link", { name: "Choose a map" })).toBeNull();
    expect(screen.getByRole("button", { name: "invite" })).toBeInTheDocument();
  });

  it("offers the quiz when nothing is due, and says how to practice", async () => {
    getProgressSummary.mockResolvedValue([
      { map: "nuke", grenadeType: "he", new: 2, learning: 0, known: 0, due: 0 },
    ]);
    render(await HomeContent());

    expect(screen.getByText("Nothing to practice today.")).toBeInTheDocument();
    expect(link("Play the map quiz")).toHaveAttribute("href", "/quiz");
    expect(screen.getByText(/Set the status/)).toBeInTheDocument();
  });

  it("tells a new account where to start", async () => {
    getProgressSummary.mockResolvedValue([]);
    render(await HomeContent());

    expect(link("Choose a map")).toHaveAttribute("href", "/maps");
    expect(link("Upload a demo")).toHaveAttribute("href", "/demos");
    expect(link("Create a set")).toHaveAttribute("href", "/sets");
    expect(screen.queryByRole("progressbar")).toBeNull();
  });

  it("links to the latest five sets and names their maps", async () => {
    getSets.mockResolvedValue(
      [6, 5, 4, 3, 2, 1].map((id) => ({
        id,
        map: "nuke",
        name: `Set ${id}`,
        lineupCount: 0,
      })),
    );
    render(await HomeContent());

    const sets = within(screen.getByRole("region", { name: "Latest sets" }));
    expect(
      sets.getAllByRole("listitem").map((item) => item.textContent),
    ).toEqual([6, 5, 4, 3, 2].map((id) => `Set ${id}Nuke · 0 lineups`));
    expect(sets.getByRole("link", { name: "All sets" })).toHaveAttribute(
      "href",
      "/sets",
    );
  });
});
