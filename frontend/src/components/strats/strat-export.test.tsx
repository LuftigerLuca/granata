import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { drawPhase } from "@/lib/strats/image";

vi.mock("@/lib/strats/image", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/lib/strats/image")>()),
  drawPhase: vi.fn(),
}));

import { StratExport } from "./strat-export";

const layer = {
  id: "default",
  slug: "default",
  name: "Default",
  position: 1,
  radar: {
    imagePath: "/mirage.png",
    width: 1024,
    height: 1024,
    originX: 0,
    originY: 0,
    scale: 1,
  },
};
const props = {
  strat: { id: "7", name: "Mid split", side: "t" as const },
  map: { slug: "mirage", name: "Mirage", layers: [layer] },
  plan: {
    players: [{ slot: 1, name: "Entry" }],
    phases: [
      {
        id: "a",
        name: "Execute",
        note: "",
        moves: [],
        throws: [],
        enemies: [],
        bomb: {},
      },
    ],
  },
  phase: 0,
};
const button = () =>
  screen.getByRole("button", { name: "Download phase as image" });
const print = () => screen.getByRole("link", { name: "Print view" });
let saved: { name: string; href: string }[];

beforeEach(() => {
  saved = [];
  vi.useFakeTimers({ shouldAdvanceTime: true });
  URL.createObjectURL = vi.fn(() => "blob:image");
  URL.revokeObjectURL = vi.fn();
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    saved.push({ name: this.download, href: this.href });
  });
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

it("leads to the print view, with the highlighted player", () => {
  const { rerender } = render(<StratExport {...props} />);
  expect(print()).toHaveAttribute("href", "/strats/7/print");
  rerender(<StratExport {...props} highlighted={1} />);
  expect(print()).toHaveAttribute("href", "/strats/7/print?player=1");
});

it("downloads the phase and leaves nothing behind", async () => {
  const blob = new Blob();
  let label: string | null = null;
  vi.mocked(drawPhase).mockImplementation(async ({ pictures }) => {
    const svg = pictures[0].render(2);
    label = svg.isConnected ? svg.getAttribute("aria-label") : null;
    return blob;
  });
  render(<StratExport {...props} highlighted={1} />);
  await userEvent.click(button());

  expect(drawPhase).toHaveBeenCalledWith(
    expect.objectContaining({ mapName: "Mirage", phase: 0, highlighted: 1 }),
  );
  expect(label).toBe("Mirage, 1. Execute");
  expect(URL.createObjectURL).toHaveBeenCalledWith(blob);
  expect(saved).toEqual([
    { name: "mid-split-phase-1-execute.png", href: "blob:image" },
  ]);
  expect(document.querySelector("svg[role=img]")).toBeNull();
  expect(URL.revokeObjectURL).not.toHaveBeenCalled();
  vi.advanceTimersByTime(60_000);
  expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:image");
});

it("says when it fails and can be tried again", async () => {
  vi.mocked(drawPhase).mockRejectedValueOnce(new Error("no"));
  render(<StratExport {...props} />);
  await userEvent.click(button());
  expect(screen.getByRole("alert")).toHaveTextContent(
    "The image could not be created. Please try again.",
  );
  expect(saved).toEqual([]);
  expect(button()).toHaveFocus();

  vi.mocked(drawPhase).mockResolvedValueOnce(new Blob());
  await userEvent.click(button());
  expect(screen.queryByRole("alert")).toBeNull();
  expect(saved).toHaveLength(1);
});

it("offers no image for a map without a radar", () => {
  render(<StratExport {...props} map={{ ...props.map, layers: [] }} />);
  expect(print()).toBeInTheDocument();
  expect(screen.queryByRole("button")).toBeNull();
});
