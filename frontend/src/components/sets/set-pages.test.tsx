import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getSets = vi.fn();
const getSet = vi.fn();
vi.mock("@/lib/sets/queries", () => ({
  getSets: () => getSets(),
  getSet: (id: string) => getSet(id),
}));
vi.mock("@/lib/lineups/queries", () => ({
  getLineups: async (map?: string) => [`all lineups (${map})`],
}));
const getShareToken = vi.fn();
const notFound = vi.fn(() => {
  throw new Error("not found");
});
vi.mock("next/navigation", () => ({ notFound: () => notFound() }));
vi.mock("@/lib/maps", () => ({ getMaps: async () => ["maps"] }));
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
  SetForm: ({ set }: { set: { name: string } }) => <p>form of {set.name}</p>,
}));
vi.mock("./delete-set", () => ({
  DeleteSet: ({ set }: { set: { name: string } }) => <p>delete {set.name}</p>,
}));

import { EditSetContent, SetContent, SetList } from "./set-page-content";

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
    set: { id, name: "A execute", description: "Fast.", editable: true },
    lineups: ["first"],
  }));
});

describe("SetList", () => {
  it("links to the sets and counts their lineups", async () => {
    getSets.mockResolvedValue([
      { id: "1", name: "A execute", lineupCount: 1 },
      { id: "2", name: "Retake", lineupCount: 0 },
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
  it("shows the set with its lineups and the whole library", async () => {
    await renderSet();

    expect(
      screen.getByRole("heading", { level: 1, name: "A execute" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Fast.")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Sets" })).toHaveAttribute(
      "href",
      "/sets",
    );
    expect(screen.getByRole("link", { name: "Edit" })).toHaveAttribute(
      "href",
      "/sets/7/edit",
    );
    expect(screen.getByText(/^lineups/)).toHaveTextContent(
      JSON.stringify({
        setId: "7",
        lineups: ["first"],
        library: ["all lineups (undefined)"],
        maps: ["maps"],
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

  it("names the origin of a copy", async () => {
    getSet.mockResolvedValue({
      set: { id: "7", name: "A execute", description: "", copiedFrom: "alice" },
      lineups: [],
    });

    await renderSet();

    expect(screen.getByText("Copied from alice")).toBeInTheDocument();
  });

  it("leaves out an empty description", async () => {
    getSet.mockResolvedValue({
      set: { id: "7", name: "A execute", description: "" },
      lineups: [],
    });

    await renderSet();

    expect(document.querySelectorAll("p")).toHaveLength(1);
  });
});

describe("EditSetContent", () => {
  it("shows the form, the deletion and the way back", async () => {
    render(await EditSetContent({ params }));

    expect(screen.getByText("form of A execute")).toBeInTheDocument();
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
