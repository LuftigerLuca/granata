import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

const getDueLineups = vi.fn();
vi.mock("@/lib/lineups/queries", () => ({
  getDueLineups: () => getDueLineups(),
}));
vi.mock("@/lib/maps", () => ({
  getMaps: async () => [{ slug: "mirage", name: "Mirage", layers: [] }],
}));
vi.mock("./practice-session", () => ({
  PracticeSession: (props: Record<string, unknown>) => (
    <p>session {JSON.stringify(props)}</p>
  ),
}));

import { PracticeContent } from "./practice-page-content";

describe("PracticeContent", () => {
  it("starts a session with the due lineups and their maps", async () => {
    const lineup = { id: "1", map: "mirage" };
    getDueLineups.mockResolvedValue({
      items: [lineup, { id: "2", map: "retired" }],
      hasMore: true,
    });

    render(await PracticeContent());

    const map = { slug: "mirage", name: "Mirage", layers: [] };
    expect(
      screen.getByText(
        `session ${JSON.stringify({ cards: [{ lineup, map }], hasMore: true })}`,
      ),
    ).toBeInTheDocument();
  });

  it("says how to get something to practice when nothing is due", async () => {
    getDueLineups.mockResolvedValue({ items: [], hasMore: false });

    render(await PracticeContent());

    expect(screen.getByText("Nothing to practice today.")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Browse the maps" }),
    ).toHaveAttribute("href", "/maps");
  });
});
