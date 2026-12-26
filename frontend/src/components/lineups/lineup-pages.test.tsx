import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/components/lineups/lineup-commands", () => ({
  LineupCommands: ({ lineup }: { lineup: { title: string } }) => (
    <p>commands for {lineup.title}</p>
  ),
}));
vi.mock("@/lib/lineups/queries", () => ({
  getLineup: async (id: string) => ({
    id,
    owner: id === "8" ? "alice" : undefined,
    map: "nuke",
    title: "Vent smoke",
    media: [{ id: "m1" }],
  }),
}));
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("not found");
  },
}));
vi.mock("@/lib/maps", () => ({
  getMap: async (slug: string) => ({ slug, name: `Map ${slug}`, layers: [] }),
}));
vi.mock("@/lib/shares/queries", () => ({
  getShareToken: async (kind: string, id: string) => `token of ${kind} ${id}`,
}));
vi.mock("@/components/shares/share-link", () => ({
  ShareLink: (props: { kind: string; id: string; token?: string }) => (
    <p>
      share {props.kind} {props.id} with {props.token}
    </p>
  ),
}));
vi.mock("@/components/lineups/lineup-progress", () => ({
  LineupProgress: ({ lineup }: { lineup: { title: string } }) => (
    <span>progress of {lineup.title}</span>
  ),
}));
vi.mock("@/components/lineups/lineup-practice", () => ({
  LineupPractice: ({ lineup }: { lineup: { title: string } }) => (
    <p>practice of {lineup.title}</p>
  ),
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
    expect(screen.getByText("progress of Vent smoke")).toBeInTheDocument();
    expect(screen.getByText("practice of Vent smoke")).toBeInTheDocument();
    expect(
      screen.getByText("share lineups 7 with token of lineups 7"),
    ).toBeInTheDocument();
  });
});

describe("the lineup of somebody else", () => {
  const params = Promise.resolve({ id: "8" });

  it("can be read and learned, but not changed or shared", async () => {
    render(await LineupContent({ params }));

    expect(screen.getByText(/^details of Vent smoke/)).toBeInTheDocument();
    expect(screen.getByText("progress of Vent smoke")).toBeInTheDocument();
    expect(screen.getByText("practice of Vent smoke")).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Edit" })).toBeNull();
    expect(screen.queryByText(/^share/)).toBeNull();
  });

  it("has no form", async () => {
    await expect(EditLineupContent({ params })).rejects.toThrow("not found");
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
    expect(screen.getByText("commands for Vent smoke")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Back to the lineup" }),
    ).toHaveAttribute("href", "/lineups/7");
  });
});
