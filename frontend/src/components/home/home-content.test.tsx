import { render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const hasOwnLineups = vi.fn();
const getNews = vi.fn();
vi.mock("@/lib/lineups/queries", () => ({
  hasOwnLineups: () => hasOwnLineups(),
}));
vi.mock("@/lib/news", () => ({ getNews: () => getNews() }));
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
  getNews.mockResolvedValue({ items: [], total: 0 });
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

  it("says that nothing is new and offers the invitation", async () => {
    render(await HomeContent());

    expect(screen.queryByRole("link", { name: "Upload a demo" })).toBeNull();
    const news = within(
      screen.getByRole("region", { name: "New since your last visit" }),
    );
    expect(
      news.getByText("Nobody has added anything since then."),
    ).toBeVisible();
    expect(news.queryByRole("list")).toBeNull();
    expect(screen.getByRole("button", { name: "invite" })).toBeInTheDocument();
  });

  const entry = {
    id: "1",
    title: "Ramp",
    count: 1,
    map: "nuke",
    owner: "bobby",
    createdAt: "2031-02-03T04:05:06Z",
  };

  it("links to what is new", async () => {
    getNews.mockResolvedValue({
      items: [
        { ...entry, kind: "lineup", id: "1" },
        { ...entry, kind: "set", id: "2" },
        { ...entry, kind: "strat", id: "3" },
        { ...entry, kind: "lineup", id: "4", count: 12 },
      ],
      total: 4,
    });
    render(await HomeContent());

    const news = within(
      screen.getByRole("region", { name: "New since your last visit" }),
    );
    expect(
      news
        .getAllByRole("link")
        .map((link) => [link.getAttribute("href"), link.textContent]),
    ).toEqual([
      ["/lineups/1", "RampLineup · Nuke · by bobby · 2031-02-03"],
      ["/sets/2", "RampSet · Nuke · by bobby · 2031-02-03"],
      ["/strats/3", "RampStrat · Nuke · by bobby · 2031-02-03"],
      ["/maps/nuke", "12 new lineupsNuke · by bobby · 2031-02-03"],
    ]);
    expect(news.queryByText(/entries/)).toBeNull();
  });

  it("says how many entries there are when not all are shown", async () => {
    getNews.mockResolvedValue({
      items: [{ ...entry, kind: "set" }],
      total: 23,
    });
    render(await HomeContent());

    expect(screen.getByText("The newest 1 of 23 entries.")).toBeVisible();
  });
});
