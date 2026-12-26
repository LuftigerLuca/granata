import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { StratPlan } from "@/lib/strats/schema";
import { StratMap } from "./strat-map";

const layer = (slug: string, name: string): MapLayer => ({
  id: slug,
  slug,
  name,
  position: 1,
  radar: {
    imagePath: `/${slug}.png`,
    width: 1024,
    height: 1024,
    originX: 0,
    originY: 0,
    scale: 1,
  },
});
const upper = layer("default", "Upper");
const mirage = { slug: "mirage", name: "Mirage", layers: [upper] };
const nuke = {
  slug: "nuke",
  name: "Nuke",
  layers: [upper, layer("lower", "Lower")],
};
const at = (x: number, y: number, on = "default") => ({ x, y: -y, layer: on });

const plan: StratPlan = {
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "" },
    { slot: 3, name: "Lurk" },
  ],
  phases: [
    {
      id: "p1",
      name: "",
      note: "",
      moves: [
        { slot: 1, note: "", path: [at(100, 100), at(200, 100)], view: 0 },
        { slot: 2, note: "", path: [at(300, 300, "lower")] },
      ],
      throws: [
        {
          id: "free",
          slot: 1,
          grenadeType: "flash",
          from: at(110, 400),
          to: at(210, 400),
        },
        {
          id: "linked",
          slot: 2,
          grenadeType: "smoke",
          from: at(310, 500),
          to: at(410, 500),
          lineupId: "l1",
          lineupTitle: "Window smoke",
        },
      ],
      enemies: [
        { id: "e1", position: at(600, 600), text: "AWP" },
        { id: "e2", position: at(700, 600), text: "" },
      ],
      bomb: { carrier: 1, planted: at(800, 800) },
    },
  ],
};

const props = { map: mirage, plan, phase: 0, onSelect: vi.fn() };
const button = (name: string) => screen.getByRole("button", { name });

beforeEach(() => {
  vi.clearAllMocks();
  // One pixel of the screen is one of the image.
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue({
    left: 0,
    top: 0,
    width: 1024,
    height: 1024,
  } as DOMRect);
});

/** Drags a marker by 50 pixels to the right. */
function drag(marker: HTMLElement, x: number, y: number) {
  const pointer = { pointerId: 1, clientY: y };
  fireEvent.pointerDown(marker, { ...pointer, clientX: x });
  fireEvent.pointerMove(marker, { ...pointer, clientX: x + 50 });
  fireEvent.pointerUp(marker, pointer);
}

describe("StratMap", () => {
  it("shows everything that happens in a phase", () => {
    const { container } = render(<StratMap {...props} />);

    expect(
      screen
        .getAllByRole("button", {
          name: /Enemy|bomb|thrown|lands|Player|Entry/,
        })
        .map((b) => b.getAttribute("aria-label")),
    ).toEqual(
      expect.arrayContaining([
        "Enemy 1: AWP",
        "Enemy 2",
        "The bomb is planted here",
        "Flash of Entry is thrown from here",
        "Flash of Entry lands here",
        "Entry with the bomb",
        "Window smoke of Player 2 is thrown from here",
        "Player 2",
      ]),
    );
    expect(container.querySelector('[data-path="path 1"]')).not.toBeNull();
    // This player only stands there.
    expect(container.querySelector('[data-path="path 2"]')).toBeNull();
    expect(container.querySelector('[data-cone="view 1"]')).not.toBeNull();
    expect(screen.queryByRole("button", { name: /Lurk/ })).toBeNull();
  });

  it("names the level on a map with several", () => {
    const lost = structuredClone(plan);
    lost.phases[0].bomb.planted!.layer = "gone";
    render(<StratMap {...props} map={nuke} plan={lost} />);

    expect(button("Player 2 on Lower")).toBeInTheDocument();
    expect(button("Enemy 2 on Upper")).toBeInTheDocument();
    expect(button("The bomb is planted here on gone")).toBeInTheDocument();
  });

  it("fades everything of the others when a player is highlighted", () => {
    const { container } = render(<StratMap {...props} highlighted={2} />);

    expect(button("Entry with the bomb")).toHaveClass("opacity-25");
    expect(button("Player 2")).not.toHaveClass("opacity-25");
    expect(container.querySelector('[data-path="path 1"]')).toHaveClass(
      "opacity-25",
    );
    expect(
      container.querySelector('[data-path="throw linked"]'),
    ).not.toHaveClass("opacity-25");
  });

  it("shows a moment of the phase", () => {
    const moment = {
      players: new Map([
        [1, { path: [at(100, 100), at(150, 100)], arrived: false }],
      ]),
      grenades: new Map([["free", at(150, 400)]]),
      planted: false,
    };
    const { container, rerender } = render(
      <StratMap {...props} moment={moment} />,
    );
    const at1 = () =>
      button("Entry with the bomb").querySelector("[data-badge] circle");

    expect(at1()).toHaveAttribute("cx", "150");
    expect(container.querySelector('[data-path="route 1"]')).toHaveClass(
      "opacity-25",
    );
    // Where somebody looks counts at the end of the way.
    expect(container.querySelector('[data-cone="view 1"]')).toBeNull();
    expect(container.querySelector('[data-path="throw free"]')).not.toBeNull();
    expect(container.querySelector('[data-path="throw linked"]')).toBeNull();
    expect(
      screen.queryByRole("button", { name: /bomb is planted/ }),
    ).toBeNull();

    rerender(
      <StratMap
        {...props}
        moment={{ ...moment, players: new Map(), planted: true }}
      />,
    );
    expect(at1()).toHaveAttribute("cx", "200");
    expect(container.querySelector('[data-path="route 1"]')).toBeNull();
    expect(button("The bomb is planted here")).toBeInTheDocument();
  });

  it("draws the lines of a live session over their phase", () => {
    const line = {
      phase: "p1",
      author: "gus",
      mine: false,
      points: [at(1, 1), at(9, 9)],
    };
    const { container } = render(
      <StratMap
        {...props}
        sketches={[
          { ...line, id: "a" },
          { ...line, id: "b", phase: "p2" },
        ]}
      />,
    );

    expect(container.querySelector('[data-path="sketch a"] > g')).toHaveClass(
      "stroke-sketch",
    );
    expect(container.querySelector('[data-path="sketch b"]')).toBeNull();
  });

  it("selects the player of a marker", () => {
    render(<StratMap {...props} />);

    fireEvent.click(button("Window smoke of Player 2 lands here"));
    expect(props.onSelect).toHaveBeenLastCalledWith(2);
    fireEvent.click(button("Entry with the bomb"));
    expect(props.onSelect).toHaveBeenLastCalledWith(1);
    fireEvent.click(button("Enemy 2"));
    expect(props.onSelect).toHaveBeenCalledTimes(2);
  });

  it("moves what does not come from a path or a lineup", () => {
    const onMove = vi.fn();
    const onDrop = vi.fn();
    render(<StratMap {...props} onMove={onMove} onDrop={onDrop} />);

    drag(button("Entry with the bomb"), 200, 100);
    drag(button("Window smoke of Player 2 lands here"), 410, 500);
    expect(onMove).not.toHaveBeenCalled();

    drag(button("Enemy 1: AWP"), 600, 600);
    expect(onMove).toHaveBeenLastCalledWith(
      { kind: "enemy", id: "e1" },
      at(650, 600),
    );
    drag(button("The bomb is planted here"), 800, 800);
    expect(onMove).toHaveBeenLastCalledWith({ kind: "bomb" }, at(850, 800));
    drag(button("Flash of Entry lands here"), 210, 400);
    expect(onMove).toHaveBeenLastCalledWith(
      { kind: "to", id: "free" },
      at(260, 400),
    );
    expect(onDrop).toHaveBeenCalledTimes(3);
  });
});
