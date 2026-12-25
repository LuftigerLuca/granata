import { render, screen } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";

const getDemoWithThrows = vi.fn();
vi.mock("@/lib/demos/queries", () => ({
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

import { DemoContent } from "./demos-page-content";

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
