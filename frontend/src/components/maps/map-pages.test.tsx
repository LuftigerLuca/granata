import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

const maps = [
  {
    id: "1",
    slug: "mirage",
    name: "Mirage",
    layers: [
      { radar: { imagePath: "/radar/mirage.png", width: 1024, height: 1024 } },
    ],
  },
  { id: "2", slug: "nuke", name: "Nuke", layers: [] },
];
vi.mock("@/lib/maps", () => ({
  getMaps: async () => maps,
  getMap: async (slug: string) => maps.find((m) => m.slug === slug),
}));
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: async (map: string, filters: { types: string[] }) => [
    { title: `${filters.types.join()} lineup of ${map}` },
  ],
  getTags: async (map: string) => [`tag of ${map}`],
}));
vi.mock("@/components/lineups/lineup-filters", () => ({
  LineupFilters: (props: { path: string; tags: string[]; count: number }) => (
    <p>
      {props.count} on {props.path} with {props.tags}
    </p>
  ),
}));
vi.mock("@/components/lineups/lineup-map", () => ({
  LineupMap: (props: {
    map: { name: string };
    lineups: { title: string }[];
    filtered: boolean;
  }) => (
    <p>
      {props.lineups.map((l) => l.title).join()} on {props.map.name}
      {props.filtered && " (filtered)"}
    </p>
  ),
}));

import { MapList } from "./map-list";
import { MapPageContent } from "./map-page-content";

describe("MapList", () => {
  it("links to every map and shows its radar, if there is one", async () => {
    const { container } = render(await MapList());

    expect(screen.getByRole("link", { name: "Mirage" })).toHaveAttribute(
      "href",
      "/maps/mirage",
    );
    expect(screen.getByRole("link", { name: "Nuke" })).toHaveAttribute(
      "href",
      "/maps/nuke",
    );
    const images = container.querySelectorAll("img");
    expect(images).toHaveLength(1);
    expect(images[0]).toHaveAttribute("src", "/radar/mirage.png");
  });
});

const content = (searchParams = {}) =>
  MapPageContent({
    params: Promise.resolve({ slug: "nuke" }),
    searchParams: Promise.resolve(searchParams),
  });

describe("MapPageContent", () => {
  it("shows the map of the slug with its lineups and filters", async () => {
    render(await content());

    expect(
      screen.getByRole("heading", { level: 1, name: "Nuke" }),
    ).toBeInTheDocument();
    expect(screen.getByText("lineup of nuke on Nuke")).toBeInTheDocument();
    expect(
      screen.getByText("1 on /maps/nuke with tag of nuke"),
    ).toBeInTheDocument();
  });

  it("filters by the query of the URL", async () => {
    render(await content({ type: "smoke" }));

    expect(
      screen.getByText("smoke lineup of nuke on Nuke (filtered)"),
    ).toBeInTheDocument();
  });

  it("offers the other maps with the same filters and marks the current one", async () => {
    render(await content({ type: "smoke" }));

    const nuke = screen.getByRole("link", { name: "Nuke" });
    expect(nuke).toHaveAttribute("aria-current", "page");
    const mirage = screen.getByRole("link", { name: "Mirage" });
    expect(mirage).toHaveAttribute("href", "/maps/mirage?type=smoke");
    expect(mirage).not.toHaveAttribute("aria-current");
  });
});
