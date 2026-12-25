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
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: async () => [
    { id: "1", map: "nuke", title: "Vent smoke" },
    { id: "2", map: "mirage", title: "Window smoke" },
  ],
}));
vi.mock("@/components/lineups/lineup-map", () => ({
  LineupMap: (props: {
    map: { name: string };
    lineups: { title: string }[];
  }) => (
    <p>
      {props.lineups.map((l) => l.title).join()} on {props.map.name}
    </p>
  ),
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
  it("shows the map of the slug with its lineups only", async () => {
    render(await MapPageContent({ params: Promise.resolve({ slug: "nuke" }) }));

    expect(
      screen.getByRole("heading", { level: 1, name: "Nuke" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Vent smoke on Nuke")).toBeInTheDocument();
  });

  it("offers the other maps and marks the current one", async () => {
    render(await MapPageContent({ params: Promise.resolve({ slug: "nuke" }) }));

    const nuke = screen.getByRole("link", { name: "Nuke" });
    expect(nuke).toHaveAttribute("aria-current", "page");
    const mirage = screen.getByRole("link", { name: "Mirage" });
    expect(mirage).toHaveAttribute("href", "/maps/mirage");
    expect(mirage).not.toHaveAttribute("aria-current");
  });
});
