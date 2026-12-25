import { render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

const getProgressSummary = vi.fn();
vi.mock("@/lib/progress/queries", () => ({
  getProgressSummary: () => getProgressSummary(),
}));
vi.mock("@/lib/maps", () => ({
  getMaps: async () => [
    { slug: "mirage", name: "Mirage" },
    { slug: "nuke", name: "Nuke" },
    { slug: "train", name: "Train" },
  ],
}));

import { ProgressContent } from "./progress-page-content";

const count = (
  map: string,
  grenadeType: string,
  [fresh, learning, known, due]: number[],
) => ({ map, grenadeType, new: fresh, learning, known, due });

const cells = (table: string) =>
  within(screen.getByRole("table", { name: `Progress on ${table}` }))
    .getAllByRole("row")
    .map((row) => [...row.children].map((cell) => cell.textContent));

describe("ProgressContent", () => {
  it("shows the counts of each map with lineups and their sum", async () => {
    getProgressSummary.mockResolvedValue([
      count("mirage", "smoke", [1, 2, 3, 1]),
      count("mirage", "he", [4, 0, 1, 1]),
      count("nuke", "flash", [0, 0, 1, 0]),
    ]);

    render(await ProgressContent());

    expect(screen.getByText("5 of 12 lineups known")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Practice 2 due lineups" }),
    ).toHaveAttribute("href", "/practice");
    expect(cells("Mirage")).toEqual([
      ["Grenade", "New", "Learning", "Known", "Due"],
      ["Smoke", "1", "2", "3", "1"],
      ["HE grenade", "4", "0", "1", "1"],
      ["All", "5", "2", "4", "2"],
    ]);
    expect(screen.getByText("4 of 11 lineups known")).toBeInTheDocument();
    // One row needs no sum.
    expect(cells("Nuke")).toEqual([
      ["Grenade", "New", "Learning", "Known", "Due"],
      ["Flash", "0", "0", "1", "0"],
    ]);
    expect(screen.getByText("1 of 1 lineup known")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Nuke" })).toHaveAttribute(
      "href",
      "/maps/nuke",
    );
    expect(screen.queryByText("Train")).not.toBeInTheDocument();
  });

  it("names a single due lineup", async () => {
    getProgressSummary.mockResolvedValue([count("nuke", "he", [0, 2, 0, 1])]);

    render(await ProgressContent());

    expect(
      screen.getByRole("link", { name: "Practice 1 due lineup" }),
    ).toBeInTheDocument();
  });

  it("says when nothing is due", async () => {
    getProgressSummary.mockResolvedValue([count("nuke", "he", [2, 0, 0, 0])]);

    render(await ProgressContent());

    expect(screen.getByText("Nothing to practice today.")).toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: /^Practice/ }),
    ).not.toBeInTheDocument();
  });

  it("leads to the maps when there are no lineups", async () => {
    getProgressSummary.mockResolvedValue([]);

    render(await ProgressContent());

    expect(screen.getByText("You have no lineups yet.")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Browse the maps" }),
    ).toHaveAttribute("href", "/maps");
  });
});
