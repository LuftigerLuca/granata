import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { Lineup } from "@/lib/lineups/schema";
vi.mock("@/components/lineups/lineup-progress", () => ({
  LineupProgress: ({ lineup }: { lineup: { title: string } }) => (
    <span>progress of {lineup.title}</span>
  ),
}));

import { LineupMap } from "./lineup-map";

const layer: MapLayer = {
  id: "1",
  slug: "default",
  name: "Default",
  position: 1,
  radar: {
    imagePath: "/radar/mirage.png",
    width: 1024,
    height: 1024,
    originX: 0,
    originY: 0,
    scale: 1,
  },
};
const map = { slug: "mirage", name: "Mirage", layers: [layer] };

const lineup = (id: string, extra: Partial<Lineup>): Lineup => ({
  id,
  map: "mirage",
  throwLayer: "default",
  targetLayer: "default",
  title: `Lineup ${id}`,
  description: "",
  grenadeType: "smoke",
  side: "t",
  technique: "jump",
  strength: "left_click",
  throw: { x: 100, y: -100 },
  target: { x: 500, y: -500 },
  pitch: 0,
  yaw: 0,
  tags: [],
  media: [],
  createdAt: "2026-12-25T00:00:00Z",
  updatedAt: "2026-12-25T00:00:00Z",
  ...extra,
});

const window = lineup("1", {
  title: "Window",
  tags: ["mid"],
  media: [{ id: "a" }, { id: "b" }],
});
const short = lineup("2", {
  title: "Short",
  grenadeType: "flash",
  side: "ct",
  technique: "standing",
  throw: { x: 300, y: -100 },
});

const preview = () => screen.getByRole("region", { name: "Preview" });
const marker = (name: string) => screen.getByRole("button", { name });

describe("LineupMap", () => {
  it("marks every lineup with the symbol of its grenade", () => {
    render(<LineupMap map={map} lineups={[window, short]} />);

    expect(
      marker("Window (Smoke)").querySelector("[data-grenade]"),
    ).toHaveAttribute("data-grenade", "smoke");
    expect(
      marker("Short (Flash)").querySelector("[data-grenade]"),
    ).toHaveAttribute("data-grenade", "flash");
    expect(preview()).toHaveTextContent("Select a marker");
  });

  it("previews the clicked lineup with its target and a link", async () => {
    const { container } = render(
      <LineupMap map={map} lineups={[window, short]} />,
    );

    await userEvent.click(marker("Window (Smoke)"));

    expect(marker("Window (Smoke)")).toHaveAttribute("aria-pressed", "true");
    expect(marker("Target of Window")).toBeInTheDocument();
    expect(container.querySelectorAll("[data-line]")).toHaveLength(1);
    const card = within(preview());
    expect(card.getByText("Smoke · T · Jump throw")).toBeInTheDocument();
    expect(card.getByText("mid")).toBeInTheDocument();
    expect(card.getByRole("img")).toHaveAttribute(
      "src",
      "/api/lineups/1/media/a",
    );
    expect(card.getByRole("link", { name: "Open Window" })).toHaveAttribute(
      "href",
      "/lineups/1",
    );

    await userEvent.click(marker("Short (Flash)"));

    expect(card.queryByText("Window")).not.toBeInTheDocument();
    expect(card.getByText("Flash · CT · Standing")).toBeInTheDocument();
    expect(card.queryByRole("img")).not.toBeInTheDocument();
    expect(card.queryByRole("list")).not.toBeInTheDocument();
  });

  it("keeps the preview on a click on the target and closes it on the map", async () => {
    render(<LineupMap map={map} lineups={[window]} />);
    await userEvent.click(marker("Window (Smoke)"));

    await userEvent.click(marker("Target of Window"));
    expect(preview()).toHaveTextContent("Open lineup");

    fireEvent.click(screen.getByRole("application"));
    expect(preview()).toHaveTextContent("Select a marker");
    expect(marker("Window (Smoke)")).toHaveAttribute("aria-pressed", "false");
  });

  it("previews all lineups from the same spot together", async () => {
    const twin = lineup("3", { title: "Connector" });
    const otherLevel = lineup("4", { title: "Below", throwLayer: "lower" });
    const otherRow = lineup("5", { title: "Beside", throw: { x: 100, y: -9 } });
    render(
      <LineupMap map={map} lineups={[window, twin, otherLevel, otherRow]} />,
    );

    await userEvent.click(marker("Connector (Smoke)"));

    expect(
      within(preview())
        .getAllByRole("link")
        .map((link) => link.getAttribute("href")),
    ).toEqual(["/lineups/1", "/lineups/3"]);
  });

  it("lists the lineups and leads to a new one", () => {
    render(<LineupMap map={map} lineups={[window]} />);

    expect(screen.getByRole("link", { name: "Window" })).toHaveAttribute(
      "href",
      "/lineups/1",
    );
    expect(screen.getByRole("link", { name: "New lineup" })).toHaveAttribute(
      "href",
      "/maps/mirage/lineups/new",
    );
  });

  it("says when there are none", () => {
    render(<LineupMap map={map} lineups={[]} />);

    expect(screen.getByText(/no lineups on this map/)).toBeInTheDocument();
    expect(preview()).toBeEmptyDOMElement();
  });

  it("says when the filters match none", () => {
    render(<LineupMap map={map} lineups={[]} filtered />);

    expect(screen.getByText(/match the filters/)).toBeInTheDocument();
  });

  it("shows the progress of the listed lineups", () => {
    render(<LineupMap map={map} lineups={[window, short]} />);

    const items = within(
      screen.getByRole("region", { name: "Your lineups" }),
    ).getAllByRole("listitem");
    expect(items[0]).toHaveTextContent("progress of Window");
    expect(items[1]).toHaveTextContent("progress of Short");
  });
});
