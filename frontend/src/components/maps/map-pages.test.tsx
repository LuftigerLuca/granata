import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

const maps = [
  { id: "1", slug: "mirage", name: "Mirage", layers: [] },
  { id: "2", slug: "nuke", name: "Nuke", layers: [] },
];
vi.mock("@/lib/maps", () => ({
  getMaps: async () => maps,
  getMap: async (slug: string) => maps.find((m) => m.slug === slug),
}));
vi.mock("@/components/maps/map-explorer", () => ({
  MapExplorer: ({ map }: { map: { name: string } }) => (
    <p>explorer of {map.name}</p>
  ),
}));
vi.mock("@/components/lineups/map-lineups", () => ({
  MapLineups: ({ mapSlug }: { mapSlug: string }) => <p>lineups on {mapSlug}</p>,
}));

import { MapList } from "./map-list";
import { MapPageContent } from "./map-page-content";

describe("MapList", () => {
  it("links to every map", async () => {
    render(await MapList());

    expect(screen.getByRole("link", { name: "Mirage" })).toHaveAttribute(
      "href",
      "/maps/mirage",
    );
    expect(screen.getByRole("link", { name: "Nuke" })).toHaveAttribute(
      "href",
      "/maps/nuke",
    );
  });
});

describe("MapPageContent", () => {
  it("shows the name, the explorer and the lineups of the map of the slug", async () => {
    render(await MapPageContent({ params: Promise.resolve({ slug: "nuke" }) }));

    expect(
      screen.getByRole("heading", { level: 1, name: "Nuke" }),
    ).toBeInTheDocument();
    expect(screen.getByText("explorer of Nuke")).toBeInTheDocument();
    expect(screen.getByText("lineups on nuke")).toBeInTheDocument();
  });
});
