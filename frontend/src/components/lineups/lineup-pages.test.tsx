import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getLineups = vi.fn();
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: () => getLineups(),
  getLineup: async (id: string) => ({
    id,
    map: "nuke",
    title: "Vent smoke",
    media: [{ id: "m1" }],
  }),
}));
vi.mock("@/lib/maps", () => ({
  getMap: async (slug: string) => ({ slug, name: `Map ${slug}`, layers: [] }),
}));
vi.mock("./lineup-form", () => ({
  LineupForm: (props: {
    map: { name: string };
    lineup?: { title: string };
    children?: ReactNode;
  }) => (
    <>
      <p>
        form for {props.lineup?.title ?? "nothing"} on {props.map.name}
      </p>
      {props.children}
    </>
  ),
}));
vi.mock("./lineup-details", () => ({
  LineupDetails: (props: {
    map: { name: string };
    lineup: { title: string };
  }) => (
    <p>
      details of {props.lineup.title} on {props.map.name}
    </p>
  ),
}));
vi.mock("./lineup-media", () => ({
  LineupMedia: (props: { lineupId: string; media: unknown[] }) => (
    <p>
      {props.media.length} screenshot of {props.lineupId}
    </p>
  ),
}));

import {
  EditLineupContent,
  LineupContent,
  NewLineupContent,
} from "./lineup-page-content";
import { MapLineups } from "./map-lineups";

beforeEach(() => vi.clearAllMocks());

describe("NewLineupContent", () => {
  it("shows an empty form for the map of the slug", async () => {
    render(
      await NewLineupContent({ params: Promise.resolve({ slug: "mirage" }) }),
    );

    expect(
      screen.getByRole("heading", { name: "New lineup on Map mirage" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText("form for nothing on Map mirage"),
    ).toBeInTheDocument();
  });
});

describe("LineupContent", () => {
  it("shows the lineup and the ways to its map and its form", async () => {
    render(await LineupContent({ params: Promise.resolve({ id: "7" }) }));

    expect(
      screen.getByRole("heading", { level: 1, name: "Vent smoke" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText("details of Vent smoke on Map nuke"),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Map nuke" })).toHaveAttribute(
      "href",
      "/maps/nuke",
    );
    expect(screen.getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/lineups/7/edit",
    );
  });
});

describe("EditLineupContent", () => {
  it("shows the form of the lineup on its map", async () => {
    render(await EditLineupContent({ params: Promise.resolve({ id: "7" }) }));

    expect(
      screen.getByRole("heading", { name: "Edit lineup" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText("form for Vent smoke on Map nuke"),
    ).toBeInTheDocument();
    expect(screen.getByText("1 screenshot of 7")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Back to the lineup" }),
    ).toHaveAttribute("href", "/lineups/7");
  });
});

describe("MapLineups", () => {
  it("links to the lineups of this map and to a new one", async () => {
    getLineups.mockResolvedValue([
      { id: "1", map: "nuke", title: "Vent smoke" },
      { id: "2", map: "mirage", title: "Window smoke" },
    ]);

    render(await MapLineups({ mapSlug: "nuke" }));

    expect(screen.getByRole("link", { name: "New lineup" })).toHaveAttribute(
      "href",
      "/maps/nuke/lineups/new",
    );
    expect(screen.getByRole("link", { name: "Vent smoke" })).toHaveAttribute(
      "href",
      "/lineups/1",
    );
    expect(screen.queryByText("Window smoke")).not.toBeInTheDocument();
  });

  it("says when there are none", async () => {
    getLineups.mockResolvedValue([]);

    render(await MapLineups({ mapSlug: "nuke" }));

    expect(screen.getByText(/no lineups on this map/)).toBeInTheDocument();
  });
});
