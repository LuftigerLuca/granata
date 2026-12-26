import { render, screen } from "@testing-library/react";
import { Suspense, type ReactElement } from "react";
import { act } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getSharedSet = vi.fn();
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
}));
vi.mock("@/lib/shares/queries", () => ({
  sharedPath: (kind: string, token: string) => `/shared/${kind}/${token}`,
  getSharedLineup: async () => ({
    owner: "alice",
    libraryId: "l9",
    lineup: { id: "7", title: "Vent smoke", map: "nuke" },
  }),
  getSharedSet: (token: string) => getSharedSet(token),
}));
vi.mock("./copy-to-library", () => ({
  CopyToLibrary: (props: {
    kind: string;
    token: string;
    libraryId?: string;
  }) => (
    <p>
      copy {props.kind} {props.token}, have {props.libraryId}
    </p>
  ),
}));
vi.mock("@/lib/maps", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/lib/maps")>()),
  getMap: async (slug: string) => ({ slug, name: `Map ${slug}`, layers: [] }),
  getMaps: async () => [{ slug: "nuke", name: "Map nuke" }],
}));
vi.mock("@/components/lineups/lineup-details", () => ({
  LineupDetails: (props: { lineup: { title: string }; sharedPath: string }) => (
    <p>
      details of {props.lineup.title} through {props.sharedPath}
    </p>
  ),
}));

import {
  SharedLineupContent,
  SharedSetContent,
  SharedSetLineupContent,
} from "./shared-page-content";

const lineup = {
  id: "7",
  title: "Vent smoke",
  map: "nuke",
  grenadeType: "smoke",
};
const set = { id: "1", map: "nuke", name: "A execute", description: "Fast." };
const params = Promise.resolve({ token: "abc", lineupId: "7" });

/** Renders async server components. */
async function show(element: ReactElement) {
  await act(async () => {
    render(<Suspense>{element}</Suspense>);
  });
}

beforeEach(() => {
  getSharedSet.mockResolvedValue({
    owner: "alice",
    libraryId: "s9",
    set,
    lineups: [lineup],
  });
});

describe("SharedLineupContent", () => {
  it("shows the lineup and who shared it", async () => {
    await show(await SharedLineupContent({ params }));

    expect(
      screen.getByRole("heading", { level: 1, name: "Vent smoke" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Map nuke · Shared by alice")).toBeInTheDocument();
    expect(
      screen.getByText("details of Vent smoke through /shared/lineups/abc"),
    ).toBeInTheDocument();
    expect(screen.getByText("copy lineups abc, have l9")).toBeInTheDocument();
    expect(screen.queryByRole("link")).toBeNull();
  });
});

describe("SharedSetContent", () => {
  it("shows the set with its map and links to its lineups", async () => {
    await show(await SharedSetContent({ params }));

    expect(
      screen.getByRole("heading", { level: 1, name: "A execute" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Map nuke · Shared by alice")).toBeInTheDocument();
    expect(screen.getByText("Fast.")).toBeInTheDocument();
    expect(screen.getByText("copy sets abc, have s9")).toBeInTheDocument();
    const link = screen.getByRole("link", { name: /Vent smoke/ });
    expect(link).toHaveAttribute("href", "/shared/sets/abc/lineups/7");
    expect(getSharedSet).toHaveBeenCalledWith("abc");
  });

  it("says when it is empty", async () => {
    getSharedSet.mockResolvedValue({
      owner: "alice",
      set: { ...set, description: "" },
      lineups: [],
    });

    await show(await SharedSetContent({ params }));

    expect(screen.getByText(/no lineups in this set/)).toBeInTheDocument();
    expect(screen.queryByText("Fast.")).toBeNull();
  });
});

describe("SharedSetLineupContent", () => {
  it("shows the lineup and the way back to the set", async () => {
    await show(await SharedSetLineupContent({ params }));

    expect(
      screen.getByText("details of Vent smoke through /shared/sets/abc"),
    ).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "A execute" })).toHaveAttribute(
      "href",
      "/shared/sets/abc",
    );
  });

  it("is a 404 for a lineup that is not in the set", async () => {
    await expect(
      SharedSetLineupContent({
        params: Promise.resolve({ token: "abc", lineupId: "8" }),
      }),
    ).rejects.toThrow("NEXT_NOT_FOUND");
  });
});
