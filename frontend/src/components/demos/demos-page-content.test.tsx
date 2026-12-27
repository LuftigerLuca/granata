import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const getDemoWithThrows = vi.fn();
const getDemoWithRounds = vi.fn();
const getDemoRound = vi.fn();
vi.mock("@/lib/demos/queries", () => ({
  getDemoWithRounds: (id: string) => getDemoWithRounds(id),
  getDemoRound: (id: string, number: number) => getDemoRound(id, number),
  getDemoWithThrows: (id: string) => getDemoWithThrows(id),
}));
vi.mock("@/lib/maps", () => ({ getMap: async (slug: string) => ({ slug }) }));
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
}));
vi.mock("@/components/demos/demo-throws", () => ({
  DemoThrows: ({ map, throws }: { map: { slug: string }; throws: [] }) => (
    <p>
      {throws.length} throws on {map.slug}
    </p>
  ),
}));

vi.mock("@/components/demos/round-picker", () => ({
  RoundPicker: ({ chosen }: { chosen: { round: number; side: string } }) => (
    <p>
      picked {chosen.round} {chosen.side}
    </p>
  ),
}));
vi.mock("@/components/demos/round-strat-form", () => ({
  RoundStratForm: ({
    map,
    details,
  }: {
    map: { slug: string };
    details: { round: { number: number } };
  }) => (
    <p>
      strat of {details.round.number} on {map.slug}
    </p>
  ),
}));

import { DemoContent, DemoStratContent } from "./demos-page-content";

const params = Promise.resolve({ id: "7" });
const demo = { id: "7", fileName: "match.dem", map: "nuke" };

beforeEach(() => vi.clearAllMocks());

it("shows the throws of the demo on its map", async () => {
  getDemoWithThrows.mockResolvedValue({ demo, throws: [{ id: "t" }] });
  render(await DemoContent({ params }));

  expect(getDemoWithThrows).toHaveBeenCalledWith("7");
  expect(
    screen.getByRole("heading", { level: 1, name: "match.dem" }),
  ).toBeInTheDocument();
  expect(screen.getByText("1 throws on nuke")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Your demos" })).toHaveAttribute(
    "href",
    "/demos",
  );
});

it("a demo without a result has no page", async () => {
  getDemoWithThrows.mockResolvedValue({
    demo: { ...demo, map: undefined },
    throws: [],
  });
  await expect(DemoContent({ params })).rejects.toThrow("NEXT_NOT_FOUND");
});

it.each([
  [2, "Make a strat from a round", "link"],
  [0, "No round of this demo was read to its end", "text"],
  [undefined, "Upload it again to use its rounds", "text"],
])("with %s rounds it says %s", async (rounds, text, kind) => {
  getDemoWithThrows.mockResolvedValue({
    demo: { ...demo, rounds },
    throws: [],
  });
  render(await DemoContent({ params }));

  const link = screen.queryByRole("link", {
    name: "Make a strat from a round",
  });
  if (kind === "link") {
    expect(link).toHaveAttribute("href", "/demos/7/strat");
  } else {
    expect(link).not.toBeInTheDocument();
    expect(screen.getByText(new RegExp(text))).toBeInTheDocument();
  }
});

describe("DemoStratContent", () => {
  const rounds = [{ number: 1 }, { number: 2 }];
  const show = async (query: Record<string, string>) =>
    render(
      await DemoStratContent({ params, searchParams: Promise.resolve(query) }),
    );

  beforeEach(() => {
    getDemoWithRounds.mockResolvedValue({
      demo: { ...demo, rounds: 2 },
      rounds,
    });
    getDemoRound.mockImplementation(async (_, number) => ({
      round: { number },
    }));
  });

  it.each([
    [{ round: "2", side: "ct" }, "picked 2 ct", "strat of 2 on nuke"],
    [{}, "picked 1 t", "strat of 1 on nuke"],
    [{ round: "9", side: "x" }, "picked 1 t", "strat of 1 on nuke"],
  ])("shows the round of the URL %j", async (query, picked, strat) => {
    await show(query);
    expect(screen.getByText(picked)).toBeInTheDocument();
    expect(screen.getByText(strat)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "match.dem" })).toHaveAttribute(
      "href",
      "/demos/7",
    );
  });

  it("explains why an old demo has no rounds", async () => {
    getDemoWithRounds.mockResolvedValue({ demo, rounds: [] });
    await show({});
    expect(screen.getByText(/Upload it again/)).toBeInTheDocument();
    expect(getDemoRound).not.toHaveBeenCalled();
  });

  it("a demo without a result has no page", async () => {
    getDemoWithRounds.mockResolvedValue({
      demo: { ...demo, map: undefined },
      rounds: [],
    });
    await expect(show({})).rejects.toThrow("NEXT_NOT_FOUND");
  });
});
