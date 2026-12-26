import { render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const hasOwnLineups = vi.fn();
const getSets = vi.fn();
vi.mock("@/lib/lineups/queries", () => ({
  hasOwnLineups: () => hasOwnLineups(),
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

beforeEach(() => {
  hasOwnLineups.mockResolvedValue(true);
  getSets.mockResolvedValue([]);
});

describe("HomeContent", () => {
  it("leads a visitor without lineups to the demos", async () => {
    hasOwnLineups.mockResolvedValue(false);
    render(await HomeContent());

    expect(screen.getByRole("link", { name: "Upload a demo" })).toHaveAttribute(
      "href",
      "/demos",
    );
  });

  it("offers the first set and the invitation", async () => {
    render(await HomeContent());

    expect(screen.queryByRole("link", { name: "Upload a demo" })).toBeNull();
    expect(screen.getByRole("link", { name: "Create a set" })).toHaveAttribute(
      "href",
      "/sets",
    );
    expect(screen.getByRole("button", { name: "invite" })).toBeInTheDocument();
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
