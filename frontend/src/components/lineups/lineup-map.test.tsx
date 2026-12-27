import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { Lineup } from "@/lib/lineups/schema";
vi.mock("@/components/lineups/lineup-favorite", () => ({
  LineupFavorite: ({ lineup }: { lineup: { title: string } }) => (
    <span>star of {lineup.title}</span>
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
  editable: true,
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
  target: { x: 800, y: -200 },
});

const preview = () => screen.getByRole("region", { name: "Preview" });
const marker = (name: string) => screen.getByRole("button", { name });

describe("LineupMap", () => {
  it("marks where the grenades land with their picture, and no throw position", () => {
    render(<LineupMap map={map} lineups={[window, short]} />);

    expect(
      marker("Window (Smoke)").querySelector("[data-grenade]"),
    ).toHaveAttribute("data-grenade", "smoke");
    expect(
      marker("Short (Flash)").querySelector("[data-grenade]"),
    ).toHaveAttribute("data-grenade", "flash");
    expect(
      screen.queryByRole("button", { name: /^Throw position/ }),
    ).toBeNull();
    expect(preview()).toHaveTextContent("Select where a grenade lands");
  });

  it("shows where the clicked lineup is thrown from, with a preview and a link", async () => {
    const { container } = render(
      <LineupMap map={map} lineups={[window, short]} />,
    );

    await userEvent.click(marker("Window (Smoke)"));

    expect(marker("Window (Smoke)")).toHaveAttribute("aria-pressed", "true");
    expect(marker("Throw position of Window")).toBeInTheDocument();
    expect(container.querySelectorAll("[data-line]")).toHaveLength(1);
    const card = within(preview());
    expect(card.getByText(/^Smoke ·/)).toHaveTextContent(
      "Smoke · T · Jump throw",
    );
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
    expect(card.getByText(/^Flash ·/)).toHaveTextContent(
      "Flash · CT · Standing",
    );
    expect(card.queryByRole("img")).not.toBeInTheDocument();
    expect(card.queryByRole("list")).not.toBeInTheDocument();
  });

  it("closes the preview on a click on the map", async () => {
    render(<LineupMap map={map} lineups={[window]} />);
    await userEvent.click(marker("Window (Smoke)"));
    expect(preview()).toHaveTextContent("Open lineup");

    fireEvent.click(screen.getByRole("application"));

    expect(preview()).toHaveTextContent("Select where a grenade lands");
    expect(marker("Window (Smoke)")).toHaveAttribute("aria-pressed", "false");
    expect(
      screen.queryByRole("button", { name: /^Throw position/ }),
    ).toBeNull();
  });

  it("offers all throw positions of a spot and picks one of them", async () => {
    const twin = lineup("3", {
      title: "Connector",
      throw: { x: 200, y: -300 },
      target: { x: 510, y: -500 },
    });
    const { container } = render(
      <LineupMap map={map} lineups={[window, twin, short]} />,
    );
    const landing = marker("Window, Connector (Smoke)");
    const links = () =>
      within(preview())
        .getAllByRole("link")
        .map((link) => link.getAttribute("href"));

    await userEvent.click(landing);
    expect(links()).toEqual(["/lineups/1", "/lineups/3"]);
    expect(container.querySelectorAll("[data-line]")).toHaveLength(2);

    await userEvent.click(marker("Throw position of Connector"));
    expect(links()).toEqual(["/lineups/3"]);
    expect(container.querySelectorAll("[data-line]")).toHaveLength(1);
    expect(marker("Throw position of Connector")).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    // The others stay on the map to compare them.
    expect(marker("Throw position of Window")).toBeInTheDocument();

    await userEvent.click(landing);
    expect(links()).toEqual(["/lineups/1", "/lineups/3"]);
  });

  it("names the level when it is thrown from another one", async () => {
    const lower = { ...layer, id: "2", slug: "lower", name: "Lower" };
    const vent = lineup("6", { title: "Vent", throwLayer: "lower" });
    render(
      <LineupMap map={{ ...map, layers: [layer, lower] }} lineups={[vent]} />,
    );

    await userEvent.click(marker("Vent (Smoke)"));

    expect(marker("Throw position of Vent on Lower")).toHaveClass("opacity-50");
    expect(preview()).toHaveTextContent("Jump throw · thrown from Lower");
    // The landing point stays visible on the level of the throw.
    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    expect(marker("Vent (Smoke)")).toHaveClass("opacity-50");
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

  it("names the owner of a lineup of somebody else", async () => {
    render(<LineupMap map={map} lineups={[{ ...window, owner: "bobby" }]} />);
    expect(screen.getByText("by bobby")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /Smoke/ }));

    expect(screen.getByRole("region", { name: "Preview" })).toHaveTextContent(
      "· by bobby",
    );
  });

  it("has a star for each of the listed lineups", () => {
    render(<LineupMap map={map} lineups={[window, short]} />);

    const items = within(
      screen.getByRole("region", { name: "Lineups" }),
    ).getAllByRole("listitem");
    expect(items[0]).toHaveTextContent("star of Window");
    expect(items[1]).toHaveTextContent("star of Short");
  });
});
