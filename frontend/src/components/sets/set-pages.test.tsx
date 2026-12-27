import { cleanup, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getSets = vi.fn();
const getSet = vi.fn();
vi.mock("@/lib/sets/queries", () => ({
  getSets: () => getSets(),
  getSet: (id: string) => getSet(id),
}));
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: async (map?: string) => [`all lineups of ${map}`],
}));
const getShareToken = vi.fn();
const notFound = vi.fn(() => {
  throw new Error("not found");
});
vi.mock("next/navigation", () => ({ notFound: () => notFound() }));
vi.mock("@/lib/maps", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/lib/maps")>()),
  getMaps: async () => [
    { slug: "ancient", name: "Ancient" },
    { slug: "mirage", name: "Mirage" },
    { slug: "nuke", name: "Nuke" },
  ],
}));
vi.mock("@/lib/shares/queries", () => ({
  getShareToken: (kind: string, id: string) => getShareToken(kind, id),
}));
vi.mock("@/components/shares/share-link", () => ({
  ShareLink: (props: Record<string, unknown>) => (
    <div>share {JSON.stringify(props)}</div>
  ),
}));
vi.mock("./set-lineups", () => ({
  SetLineups: (props: Record<string, unknown>) => (
    <p>lineups {JSON.stringify(props)}</p>
  ),
}));
vi.mock("./set-form", () => ({
  SetForm: ({
    set,
    maps,
  }: {
    set?: { name: string };
    maps?: { name: string }[];
  }) => <p>form of {set?.name ?? maps?.map((m) => m.name).join()}</p>,
}));
vi.mock("./delete-set", () => ({
  DeleteSet: ({ set }: { set: { name: string } }) => <p>delete {set.name}</p>,
}));

import {
  EditSetContent,
  NewSet,
  SetContent,
  SetList,
} from "./set-page-content";

const params = Promise.resolve({ id: "7" });

async function renderSet() {
  render(await SetContent({ params }));
}

beforeEach(() => {
  getShareToken.mockReset();
  getShareToken.mockImplementation(
    async (kind: string, id: string) => `token of ${kind} ${id}`,
  );
  getSet.mockImplementation(async (id: string) => ({
    set: {
      id,
      map: "mirage",
      name: "A execute",
      description: "Fast.",
      editable: true,
    },
    lineups: ["first"],
  }));
});

describe("NewSet", () => {
  it("offers the maps", async () => {
    render(await NewSet());

    expect(screen.getByText("form of Ancient,Mirage,Nuke")).toBeInTheDocument();
  });
});

describe("SetList", () => {
  it("groups the sets by map in the order of the maps", async () => {
    getSets.mockResolvedValue([
      { id: "1", map: "cache", name: "Old", lineupCount: 0 },
      { id: "2", map: "nuke", name: "Ramp", lineupCount: 0 },
      { id: "3", map: "mirage", name: "Retake", lineupCount: 0 },
      { id: "4", map: "nuke", name: "Outside", lineupCount: 0 },
    ]);

    render(await SetList());

    // Cache is not active any more; Ancient has no sets.
    expect(
      screen.getAllByRole("region").map((region) => region.textContent),
    ).toEqual([
      "MirageRetake0 lineups",
      "NukeRamp0 lineupsOutside0 lineups",
      "cacheOld0 lineups",
    ]);
    expect(screen.getByRole("region", { name: "Nuke" })).toBeInTheDocument();
  });

  it("links to the sets and counts their lineups", async () => {
    getSets.mockResolvedValue([
      { id: "1", map: "nuke", name: "A execute", lineupCount: 1 },
      { id: "2", map: "nuke", name: "Retake", lineupCount: 0 },
    ]);

    render(await SetList());

    const links = screen.getAllByRole("link");
    expect(links[0]).toHaveAttribute("href", "/sets/1");
    expect(links[0]).toHaveTextContent("A execute1 lineup");
    expect(links[1]).toHaveTextContent("Retake0 lineups");
  });

  it("names the owner of a set of somebody else", async () => {
    getSets.mockResolvedValue([
      {
        id: "1",
        map: "nuke",
        name: "A execute",
        lineupCount: 2,
        owner: "alice",
      },
    ]);

    render(await SetList());

    expect(screen.getByRole("link")).toHaveTextContent(
      "A execute2 lineups · by alice",
    );
  });

  it("says when there are none", async () => {
    getSets.mockResolvedValue([]);

    render(await SetList());

    expect(screen.getByText("There are no sets yet.")).toBeInTheDocument();
  });
});

describe("SetContent", () => {
  it("shows the set with its map, its lineups and all lineups of the map", async () => {
    await renderSet();

    expect(
      screen.getByRole("heading", { level: 1, name: "A execute" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Fast.")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Sets" })).toHaveAttribute(
      "href",
      "/sets",
    );
    expect(screen.getByRole("link", { name: "Mirage" })).toHaveAttribute(
      "href",
      "/maps/mirage",
    );
    expect(screen.getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/sets/7/edit",
    );
    expect(screen.getByText(/^lineups/)).toHaveTextContent(
      JSON.stringify({
        setId: "7",
        lineups: ["first"],
        library: ["all lineups of mirage"],
        map: { slug: "mirage", name: "Mirage" },
        editable: true,
      }),
    );
    expect(screen.getByText(/^share/)).toHaveTextContent(
      JSON.stringify({
        kind: "sets",
        id: "7",
        token: "token of sets 7",
      }),
    );
  });

  it("only shows the set to somebody else", async () => {
    getSet.mockResolvedValue({
      set: {
        id: "7",
        map: "mirage",
        name: "A execute",
        description: "",
        editable: false,
        owner: "alice",
      },
      lineups: [],
    });

    await renderSet();

    expect(screen.getByText("Set of alice")).toBeVisible();
    expect(screen.getByText(/^lineups/)).toHaveTextContent('"editable":false');
    expect(screen.queryByRole("link", { name: "Edit" })).toBeNull();
    expect(screen.queryByText(/^share/)).toBeNull();
    expect(getShareToken).not.toHaveBeenCalled();
  });

  it("lets an admin change the set of somebody else, but not share it", async () => {
    getSet.mockResolvedValue({
      set: {
        id: "7",
        map: "mirage",
        name: "A execute",
        description: "",
        editable: true,
        owner: "alice",
      },
      lineups: [],
    });

    await renderSet();
    expect(screen.getByRole("note")).toHaveTextContent(
      "This set belongs to alice.",
    );
    expect(screen.getByRole("link", { name: "Edit" })).toBeInTheDocument();
    expect(screen.getByText(/^lineups/)).toHaveTextContent(
      "all lineups of mirage",
    );
    expect(screen.queryByText(/^share/)).toBeNull();
    expect(getShareToken).not.toHaveBeenCalled();
    cleanup();

    render(await EditSetContent({ params }));
    expect(screen.getByRole("note")).toHaveTextContent("belongs to alice");
  });

  it("names the origin of a copy", async () => {
    getSet.mockResolvedValue({
      set: {
        id: "7",
        map: "mirage",
        name: "A execute",
        description: "",
        copiedFrom: "alice",
      },
      lineups: [],
    });

    await renderSet();

    expect(screen.getByText("Copied from alice")).toBeInTheDocument();
  });

  it("leaves out an empty description", async () => {
    getSet.mockResolvedValue({
      set: { id: "7", map: "mirage", name: "A execute", description: "" },
      lineups: [],
    });

    await renderSet();

    expect(document.querySelectorAll("p")).toHaveLength(2);
  });
});

describe("EditSetContent", () => {
  it("shows the form, the deletion and the way back", async () => {
    render(await EditSetContent({ params }));

    expect(screen.getByText("form of A execute")).toBeInTheDocument();
    expect(screen.getByText(/^Map: Mirage\./)).toBeInTheDocument();
    expect(screen.getByText("delete A execute")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Back to the set" }),
    ).toHaveAttribute("href", "/sets/7");
  });

  it("does not exist for somebody else", async () => {
    getSet.mockResolvedValue({ set: { id: "7", editable: false } });

    await expect(EditSetContent({ params })).rejects.toThrow("not found");
  });
});
