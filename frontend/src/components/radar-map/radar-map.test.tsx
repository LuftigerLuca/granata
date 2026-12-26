import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { RadarMap, type MapLayer, type MapMarker } from "./radar-map";

// The origin is (0, 0) and the scale 1, so the pixel of a game position (x, y) is (x, -y).
function layer(
  slug: string,
  name: string,
  extra: Partial<MapLayer> = {},
): MapLayer {
  return {
    id: `id-${slug}`,
    slug,
    name,
    position: 1,
    radar: {
      imagePath: `/radar/${slug}.png`,
      width: 1024,
      height: 1024,
      originX: 0,
      originY: 0,
      scale: 1,
    },
    ...extra,
  };
}

const single = [layer("default", "Default")];
const nuke = [
  layer("default", "Upper", { altitudeMin: -495, altitudeMax: 10000 }),
  layer("lower", "Lower", {
    position: 2,
    altitudeMin: -10000,
    altitudeMax: -495,
  }),
];

const frame = {
  left: 0,
  top: 0,
  width: 512,
  height: 512,
  right: 512,
  bottom: 512,
  x: 0,
  y: 0,
} as DOMRect;

function renderMap(props: Partial<Parameters<typeof RadarMap>[0]> = {}) {
  const result = render(<RadarMap layers={single} {...props} />);
  const svg = screen.getByRole("application");
  svg.getBoundingClientRect = () => frame;
  return { ...result, svg };
}

function viewBox(svg: Element) {
  return svg.getAttribute("viewBox")!.split(" ").map(Number);
}

const marker = (
  id: string,
  x: number,
  y: number,
  extra: Partial<MapMarker> = {},
): MapMarker => ({
  id,
  label: `Marker ${id}`,
  position: { x, y },
  ...extra,
});

describe("the image", () => {
  it("shows the radar of the first layer in full", () => {
    const { svg } = renderMap({ label: "Mirage" });

    expect(svg).toHaveAccessibleName("Mirage");
    expect(svg.querySelector("image")).toHaveAttribute(
      "href",
      "/radar/default.png",
    );
    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
  });

  it("explains when no layer has a radar", () => {
    render(
      <RadarMap
        layers={[{ id: "1", slug: "default", name: "Default", position: 1 }]}
      />,
    );

    expect(screen.getByRole("status")).toHaveTextContent(
      "No radar image is available",
    );
    expect(screen.queryByRole("application")).not.toBeInTheDocument();
  });

  it("falls back to the first layer when the layers change", () => {
    const { rerender } = render(<RadarMap layers={nuke} />);
    rerender(<RadarMap layers={[layer("other", "Other")]} />);

    expect(
      screen.getByRole("application").querySelector("image"),
    ).toHaveAttribute("href", "/radar/other.png");
  });
});

describe("the layer switch", () => {
  it("is not shown for a map with one layer", () => {
    renderMap();
    expect(screen.queryByRole("tablist")).not.toBeInTheDocument();
  });

  it("switches the radar image", async () => {
    const { svg } = renderMap({ layers: nuke });
    expect(screen.getByRole("tab", { name: "Upper" })).toHaveAttribute(
      "aria-selected",
      "true",
    );

    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));

    expect(svg.querySelector("image")).toHaveAttribute(
      "href",
      "/radar/lower.png",
    );
    expect(screen.getByRole("tab", { name: "Lower" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });

  it.each([
    ["lower", "/radar/lower.png"],
    ["unknown", "/radar/default.png"],
  ])("can start on another layer: %s", (initialLayer, image) => {
    const { svg } = renderMap({ layers: nuke, initialLayer });

    expect(svg.querySelector("image")).toHaveAttribute("href", image);
  });

  it("only shows the layers that have a radar", () => {
    renderMap({
      layers: [...nuke, { id: "x", slug: "x", name: "No radar", position: 3 }],
    });
    expect(screen.getAllByRole("tab")).toHaveLength(2);
  });
});

describe("markers and lines", () => {
  it("draws a marker with a grenade as the symbol of its type", () => {
    renderMap({
      markers: [
        marker("a", 100, -200, { grenade: "smoke" }),
        marker("b", 100, -200, { grenade: "he" }),
      ],
    });

    const smoke = screen.getByRole("button", { name: "Marker a" });
    expect(smoke.querySelector("circle")).toHaveAttribute("cx", "100");
    const he = screen.getByRole("button", { name: "Marker b" });
    expect(he.querySelector("[data-grenade]")).toHaveAttribute(
      "data-grenade",
      "he",
    );
  });

  it("places markers at the pixel of their game position", () => {
    const { svg } = renderMap({
      markers: [
        marker("a", 200, -300),
        marker("b", 10, -20, { kind: "target" }),
      ],
    });

    const a = svg.querySelector('[data-marker="a"] circle')!;
    expect(a).toHaveAttribute("cx", "200");
    expect(a).toHaveAttribute("cy", "300");
    expect(
      screen.getByRole("button", { name: "Marker a" }),
    ).toBeInTheDocument();
    expect(svg.querySelector('[data-marker="b"] circle')).toHaveClass(
      "fill-transparent",
    );
    expect(a).toHaveClass("fill-primary");
  });

  it("highlights the selected marker", () => {
    const { svg } = renderMap({
      markers: [marker("a", 1, -1), marker("b", 2, -2)],
      selectedMarkerId: "b",
    });

    expect(screen.getByRole("button", { name: "Marker b" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(screen.getByRole("button", { name: "Marker a" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
    expect(
      Number(svg.querySelector('[data-marker="b"] circle')!.getAttribute("r")),
    ).toBeGreaterThan(
      Number(svg.querySelector('[data-marker="a"] circle')!.getAttribute("r")),
    );
  });

  it("draws a muted marker smaller and paler, but as easy to hit", () => {
    const { svg } = renderMap({
      markers: [marker("a", 1, -1), marker("b", 2, -2, { muted: true })],
    });
    const radii = (id: string) =>
      [...svg.querySelectorAll(`[data-marker="${id}"] circle`)].map((c) =>
        Number(c.getAttribute("r")),
      );

    const [dot, area] = radii("a");
    const [mutedDot, mutedArea] = radii("b");
    expect(mutedDot).toBeLessThan(dot);
    expect(mutedArea).toBe(area);
    expect(screen.getByRole("button", { name: "Marker b" })).toHaveClass(
      "opacity-65",
    );
  });

  it("draws selected markers above the muted ones, where they can be clicked", () => {
    const onMarkerClick = vi.fn();
    const onMapClick = vi.fn();
    const markers = [
      marker("the first", 1, -1, { selected: true }),
      marker("b", 2, -2, { muted: true }),
    ];
    const { svg } = renderMap({ markers, onMarkerClick, onMapClick });

    const raised = svg.querySelectorAll("[data-raised]");
    expect(raised).toHaveLength(1);
    expect(svg.lastElementChild).toBe(raised[0]);
    expect(raised[0]).toHaveAttribute(
      "href",
      `#${screen.getByRole("button", { name: "Marker the first" }).id}`,
    );
    fireEvent.click(raised[0]);
    expect(onMarkerClick).toHaveBeenCalledExactlyOnceWith(markers[0]);
    expect(onMapClick).not.toHaveBeenCalled();
  });

  it("does not fail without a handler for a marker above the others", () => {
    const { svg } = renderMap({
      markers: [
        marker("a", 1, -1, { selected: true }),
        marker("b", 2, -2, { muted: true }),
      ],
    });
    fireEvent.click(svg.querySelector("[data-raised]")!);
  });

  it("draws lines between game positions", () => {
    const { svg } = renderMap({
      lines: [{ id: "l", from: { x: 100, y: -100 }, to: { x: 400, y: -250 } }],
    });

    const line = svg.querySelector('[data-line="l"]')!;
    expect(line).toHaveAttribute("x1", "100");
    expect(line).toHaveAttribute("y1", "100");
    expect(line).toHaveAttribute("x2", "400");
    expect(line).toHaveAttribute("y2", "250");
  });

  it("shows a marker with an altitude only on the layer of that altitude", async () => {
    renderMap({
      layers: nuke,
      markers: [
        marker("anywhere", 1, -1),
        { id: "up", label: "Up", position: { x: 1, y: -1, z: 0 } },
        { id: "down", label: "Down", position: { x: 1, y: -1, z: -600 } },
      ],
    });
    const names = () =>
      screen
        .getAllByRole("button")
        .map((b) => b.getAttribute("aria-label"))
        .filter(
          (n) => n !== null && !n.startsWith("Zoom") && n !== "Reset view",
        );

    expect(names()).toEqual(["Marker anywhere", "Up"]);
    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    expect(names()).toEqual(["Marker anywhere", "Down"]);
  });

  it("shows a marker with a layer only on that layer", async () => {
    renderMap({
      layers: nuke,
      markers: [
        {
          id: "a",
          label: "On lower",
          position: { x: 1, y: -1, z: 0 },
          layer: "lower",
        },
        marker("b", 2, -2),
      ],
    });
    const names = () =>
      screen
        .getAllByRole("button")
        .map((b) => b.getAttribute("aria-label"))
        .filter((n) => n?.startsWith("On") || n?.startsWith("Marker"));

    // the layer wins over the altitude, which would put the marker on the upper layer
    expect(names()).toEqual(["Marker b"]);
    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    expect(names()).toEqual(["On lower", "Marker b"]);
  });

  it("shows a marker faintly on the other layers when it asks for it", async () => {
    renderMap({
      layers: nuke,
      markers: [marker("a", 1, -1, { layer: "lower", everyLayer: true })],
    });
    const a = screen.getByRole("button", { name: "Marker a" });
    expect(a).toHaveClass("opacity-50");

    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    expect(a).not.toHaveClass("opacity-50");
  });

  it("counts what a marker stands for, from two on", () => {
    const { svg } = renderMap({
      markers: [
        marker("a", 1, -1, { count: 1 }),
        marker("b", 2, -2, { count: 2 }),
      ],
    });

    expect(svg.querySelectorAll("[data-count]")).toHaveLength(1);
    expect(svg.querySelector('[data-marker="b"] text')).toHaveTextContent("2");
  });

  it("reports a clicked marker, with the mouse and the keyboard, but not as a click on the map", () => {
    const onMarkerClick = vi.fn();
    const onMapClick = vi.fn();
    renderMap({ markers: [marker("a", 200, -300)], onMarkerClick, onMapClick });
    const button = screen.getByRole("button", { name: "Marker a" });

    fireEvent.click(button);
    fireEvent.keyDown(button, { key: "Enter" });
    fireEvent.keyDown(button, { key: " " });
    fireEvent.keyDown(button, { key: "x" });

    expect(onMarkerClick).toHaveBeenCalledTimes(3);
    expect(onMarkerClick).toHaveBeenCalledWith(
      expect.objectContaining({ id: "a" }),
    );
    expect(onMapClick).not.toHaveBeenCalled();
  });

  it("does not fail without handlers", () => {
    renderMap({ markers: [marker("a", 1, -1)] });
    const button = screen.getByRole("button", { name: "Marker a" });

    fireEvent.click(button);
    fireEvent.keyDown(button, { key: "Enter" });
    fireEvent.click(screen.getByRole("application"), {
      clientX: 10,
      clientY: 10,
    });
  });
});

describe("clicking the map", () => {
  it("returns the game position and the layer", () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ layers: nuke, onMapClick });

    // the middle of the frame is the pixel (512, 512), the game position (512, -512)
    fireEvent.click(svg, { clientX: 256, clientY: 256 });

    expect(onMapClick).toHaveBeenCalledWith({
      x: 512,
      y: -512,
      layer: "default",
    });
  });

  it("takes zoom and layer into account", async () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ layers: nuke, onMapClick });
    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));

    fireEvent.click(svg, { clientX: 256, clientY: 256 });

    // zooming from the middle keeps the middle of the image in the middle
    const { x, y, layer } = onMapClick.mock.calls[0][0];
    expect(x).toBeCloseTo(512, 6);
    expect(y).toBeCloseTo(-512, 6);
    expect(layer).toBe("lower");
  });
});

describe("dragging", () => {
  async function zoomedIn() {
    const result = renderMap({ onMapClick: vi.fn() });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    return result;
  }

  it("pans the view with every movement and does not count as a click", async () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ onMapClick });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    const [x0, y0] = viewBox(svg);

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 300, clientY: 300 });
    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 250, clientY: 280 }); // starts the drag
    const [xFirst] = viewBox(svg);
    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 200, clientY: 260 }); // continues it
    fireEvent.pointerUp(svg, { pointerId: 1, clientX: 200, clientY: 260 });
    fireEvent.click(svg, { clientX: 200, clientY: 260 });

    const [x1, y1, size] = viewBox(svg);
    // dragging to the left shows what is on the right: 100 of 512 screen pixels of the window
    expect(xFirst).toBeGreaterThan(x0);
    expect(x1 - x0).toBeCloseTo((100 / 512) * size, 6);
    expect(y1 - y0).toBeCloseTo((40 / 512) * size, 6);
    expect(onMapClick).not.toHaveBeenCalled();
  });

  it("clicks again after a drag", async () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ onMapClick });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 300, clientY: 300 });
    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 250, clientY: 300 });
    fireEvent.pointerUp(svg, { pointerId: 1 });
    // no click event arrives after this drag; the next press starts fresh

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 100, clientY: 100 });
    fireEvent.pointerUp(svg, { pointerId: 1, clientX: 100, clientY: 100 });
    fireEvent.click(svg, { clientX: 100, clientY: 100 });

    expect(onMapClick).toHaveBeenCalledTimes(1);
  });

  it("treats a small movement as a click", async () => {
    const { svg } = await zoomedIn();
    const before = viewBox(svg);

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 300, clientY: 300 });
    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 302, clientY: 301 });
    fireEvent.pointerUp(svg, { pointerId: 1 });

    expect(viewBox(svg)).toEqual(before);
  });

  it("ignores pointer movement without a pressed pointer", async () => {
    const { svg } = await zoomedIn();
    const before = viewBox(svg);

    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 10, clientY: 10 });

    expect(viewBox(svg)).toEqual(before);
  });
});

describe("dragging a marker", () => {
  const press = (target: Element, clientX: number, clientY: number) =>
    fireEvent.pointerDown(target, { pointerId: 1, clientX, clientY });
  const move = (svg: Element, clientX: number, clientY: number) =>
    fireEvent.pointerMove(svg, { pointerId: 1, clientX, clientY });

  it("reports the new position, keeps the grip and does not pan", async () => {
    const onMarkerMove = vi.fn();
    const onMapClick = vi.fn();
    const a = marker("a", 512, -512);
    const { svg } = renderMap({ markers: [a], onMarkerMove, onMapClick });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    await userEvent.click(screen.getByRole("button", { name: "Reset view" }));
    const before = viewBox(svg);
    const circle = svg.querySelector('[data-marker="a"] circle')!;

    // the marker is at (256, 256) on the screen and is grabbed 2 pixels beside its center
    press(circle, 258, 256);
    move(svg, 260, 256); // too short for a drag
    expect(onMarkerMove).not.toHaveBeenCalled();
    move(svg, 308, 206);
    fireEvent.pointerUp(svg, { pointerId: 1 });
    fireEvent.click(svg, { clientX: 308, clientY: 206 });

    expect(onMarkerMove).toHaveBeenCalledTimes(1);
    expect(onMarkerMove).toHaveBeenCalledWith(a, {
      x: 612,
      y: -412,
      layer: "default",
    });
    expect(viewBox(svg)).toEqual(before);
    expect(onMapClick).not.toHaveBeenCalled();
  });

  it("stays on the image", () => {
    const onMarkerMove = vi.fn();
    const { svg } = renderMap({
      markers: [marker("a", 512, -512)],
      onMarkerMove,
    });

    press(svg.querySelector('[data-marker="a"]')!, 256, 256);
    move(svg, 900, -50);

    expect(onMarkerMove.mock.calls[0][1]).toMatchObject({ x: 1024, y: 0 });
  });

  it("pans when the map is dragged beside the markers", async () => {
    const onMarkerMove = vi.fn();
    const { svg } = renderMap({
      markers: [marker("a", 512, -512)],
      onMarkerMove,
    });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    const before = viewBox(svg);

    press(svg, 100, 100);
    move(svg, 50, 100);

    expect(onMarkerMove).not.toHaveBeenCalled();
    expect(viewBox(svg)).not.toEqual(before);
  });

  it("pans on a marker when markers cannot be moved", async () => {
    const { svg } = renderMap({ markers: [marker("a", 512, -512)] });
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    const before = viewBox(svg);

    press(svg.querySelector('[data-marker="a"]')!, 256, 256);
    move(svg, 200, 256);

    expect(viewBox(svg)).not.toEqual(before);
  });

  it("lets go of the marker when a second finger starts a pinch", () => {
    const onMarkerMove = vi.fn();
    const { svg } = renderMap({
      markers: [marker("a", 512, -512)],
      onMarkerMove,
    });

    press(svg.querySelector('[data-marker="a"]')!, 256, 256);
    fireEvent.pointerDown(svg, { pointerId: 2, clientX: 300, clientY: 256 });
    fireEvent.pointerMove(svg, { pointerId: 2, clientX: 400, clientY: 256 });
    fireEvent.pointerUp(svg, { pointerId: 2 });
    move(svg, 200, 200);

    expect(onMarkerMove).not.toHaveBeenCalled();
    expect(viewBox(svg)[2]).toBeLessThan(1024);
  });
});

describe("pinching", () => {
  it("zooms when two fingers move apart and does not click afterwards", () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ onMapClick });

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 200, clientY: 256 });
    fireEvent.pointerDown(svg, { pointerId: 2, clientX: 300, clientY: 256 });
    fireEvent.pointerMove(svg, { pointerId: 2, clientX: 400, clientY: 256 });

    expect(viewBox(svg)[2]).toBeCloseTo(512, 6); // the distance doubled from 100 to 200
    fireEvent.pointerUp(svg, { pointerId: 2 });
    fireEvent.pointerUp(svg, { pointerId: 1 });
    fireEvent.click(svg, { clientX: 200, clientY: 256 });
    expect(onMapClick).not.toHaveBeenCalled();
  });

  it("zooms out when the fingers move together", async () => {
    const { svg } = renderMap();
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));
    const before = viewBox(svg)[2];

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 100, clientY: 256 });
    fireEvent.pointerDown(svg, { pointerId: 2, clientX: 400, clientY: 256 });
    fireEvent.pointerMove(svg, { pointerId: 2, clientX: 300, clientY: 256 });

    expect(viewBox(svg)[2]).toBeGreaterThan(before);
  });

  it("copes with two fingers at the same spot", () => {
    const { svg } = renderMap();

    fireEvent.pointerDown(svg, { pointerId: 1, clientX: 200, clientY: 200 });
    fireEvent.pointerDown(svg, { pointerId: 2, clientX: 200, clientY: 200 });
    fireEvent.pointerMove(svg, { pointerId: 2, clientX: 260, clientY: 200 });

    expect(viewBox(svg)[2]).toBeLessThan(1024);
    fireEvent.pointerCancel(svg, { pointerId: 2 });
    fireEvent.pointerCancel(svg, { pointerId: 1 });
  });
});

describe("the mouse wheel", () => {
  it("zooms in and out and keeps the page from scrolling", () => {
    const { svg } = renderMap();

    expect(
      fireEvent.wheel(svg, { deltaY: -100, clientX: 256, clientY: 256 }),
    ).toBe(false);
    const zoomedIn = viewBox(svg)[2];
    expect(zoomedIn).toBeLessThan(1024);

    fireEvent.wheel(svg, { deltaY: 100, clientX: 256, clientY: 256 });
    expect(viewBox(svg)[2]).toBeGreaterThan(zoomedIn);
  });

  it("zooms towards the pointer", () => {
    const { svg } = renderMap();

    fireEvent.wheel(svg, { deltaY: -100, clientX: 0, clientY: 0 });

    expect(viewBox(svg).slice(0, 2)).toEqual([0, 0]);
  });
});

describe("the buttons", () => {
  it("zoom in until the limit and out again", async () => {
    const { svg } = renderMap();
    const zoomIn = screen.getByRole("button", { name: "Zoom in" });
    const zoomOut = screen.getByRole("button", { name: "Zoom out" });
    expect(zoomOut).toBeDisabled();

    for (let i = 0; i < 6; i++) await userEvent.click(zoomIn);
    expect(viewBox(svg)[2]).toBe(128);
    expect(zoomIn).toBeDisabled();

    await userEvent.click(zoomOut);
    expect(viewBox(svg)[2]).toBeGreaterThan(128);
  });

  it("reset the view", async () => {
    const { svg } = renderMap();
    await userEvent.click(screen.getByRole("button", { name: "Zoom in" }));

    await userEvent.click(screen.getByRole("button", { name: "Reset view" }));

    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
  });
});

describe("the keyboard", () => {
  it("zooms with + = - and resets with 0", () => {
    const { svg } = renderMap();

    fireEvent.keyDown(svg, { key: "+" });
    const first = viewBox(svg)[2];
    expect(first).toBeLessThan(1024);
    fireEvent.keyDown(svg, { key: "=" });
    expect(viewBox(svg)[2]).toBeLessThan(first);
    fireEvent.keyDown(svg, { key: "-" });
    expect(viewBox(svg)[2]).toBeCloseTo(first, 6);
    fireEvent.keyDown(svg, { key: "0" });
    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
  });

  it("pans with the arrow keys", () => {
    const { svg } = renderMap();
    fireEvent.keyDown(svg, { key: "+" });
    const [x, y, size] = viewBox(svg);

    fireEvent.keyDown(svg, { key: "ArrowRight" });
    expect(viewBox(svg)[0]).toBeCloseTo(x + size * 0.1, 6);
    fireEvent.keyDown(svg, { key: "ArrowLeft" });
    expect(viewBox(svg)[0]).toBeCloseTo(x, 6);
    fireEvent.keyDown(svg, { key: "ArrowDown" });
    expect(viewBox(svg)[1]).toBeCloseTo(y + size * 0.1, 6);
    fireEvent.keyDown(svg, { key: "ArrowUp" });
    expect(viewBox(svg)[1]).toBeCloseTo(y, 6);
  });

  it("leaves other keys alone", () => {
    const { svg } = renderMap();

    expect(fireEvent.keyDown(svg, { key: "a" })).toBe(true);
    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
  });
});

describe("markers of a plan", () => {
  it.each([
    ["circle", "circle"],
    ["square", "rect"],
    ["diamond", "polygon"],
  ] as const)("draws a %s with its text", (shape, element) => {
    const { svg } = renderMap({
      markers: [
        marker("a", 10, -10, {
          badge: { shape, text: "7", className: "fill-player-1" },
        }),
      ],
    });

    const badge = svg.querySelector(`[data-badge="${shape}"]`)!;
    expect(badge.querySelector(element)).toHaveClass("fill-player-1");
    expect(badge).toHaveTextContent("7");
  });

  it("can be small and without a text, tagged and faded", () => {
    const badge = { shape: "circle", className: "fill-player-1" } as const;
    const { svg } = renderMap({
      markers: [
        marker("small", 10, -10, { badge: { ...badge, small: true } }),
        marker("tagged", 10, -10, { badge, tag: "C4", faded: true }),
      ],
    });

    const radius = (id: string) =>
      Number(
        svg
          .querySelector(`[data-marker="${id}"] [data-badge] circle`)!
          .getAttribute("r"),
      );
    expect(radius("small")).toBeLessThan(radius("tagged"));
    expect(svg.querySelector("[data-badge] text")).toBeNull();
    const tagged = screen.getByRole("button", { name: "Marker tagged" });
    expect(tagged).toHaveClass("opacity-25");
    expect(tagged.querySelector("[data-count]")).toHaveTextContent("C4");
  });

  it("makes room for a longer tag", () => {
    const { svg } = renderMap({
      markers: [
        marker("a", 1, -1, { tag: "ab" }),
        marker("b", 1, -1, { tag: "abc" }),
      ],
    });
    const [short, long] = [...svg.querySelectorAll("[data-count] circle")].map(
      (c) => Number(c.getAttribute("r")),
    );
    expect(long).toBeGreaterThan(short);
  });

  it("only moves the markers that are not fixed and says when one is let go", () => {
    const onMarkerMove = vi.fn();
    const onMarkerDrop = vi.fn();
    const { svg } = renderMap({
      markers: [
        marker("free", 200, -200),
        marker("fixed", 400, -400, { fixed: true }),
      ],
      onMarkerMove,
      onMarkerDrop,
    });
    const drag = (id: string, at: number) => {
      const target = svg.querySelector(`[data-marker="${id}"] circle`)!;
      fireEvent.pointerDown(target, { pointerId: 1, clientX: at, clientY: at });
      fireEvent.pointerMove(svg, {
        pointerId: 1,
        clientX: at + 20,
        clientY: at,
      });
      fireEvent.pointerUp(svg, { pointerId: 1 });
    };

    drag("fixed", 200);
    expect(onMarkerMove).not.toHaveBeenCalled();
    expect(onMarkerDrop).not.toHaveBeenCalled();

    drag("free", 100);
    expect(onMarkerMove).toHaveBeenCalled();
    expect(onMarkerDrop).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Marker fixed" })).toHaveClass(
      "cursor-pointer",
    );
  });
});

describe("paths and cones", () => {
  const path = {
    id: "p",
    className: "stroke-player-1",
    points: [
      { x: 0, y: 0, layer: "default" },
      { x: 10, y: -20, layer: "lower" },
      { x: 30, y: -20, layer: "lower" },
    ],
  };

  it("draws a path over the levels, pale where it is on another one", () => {
    const { svg } = renderMap({ layers: nuke, paths: [path] });

    const lines = [...svg.querySelectorAll('[data-path="p"] > g')];
    expect(
      lines.map((l) => l.querySelector("polyline")!.getAttribute("points")),
    ).toEqual(["0,0 10,20", "10,20 30,20"]);
    expect(lines[0]).not.toHaveClass("opacity-35");
    expect(lines[1]).toHaveClass("opacity-35");
  });

  it("can dash and fade a path", () => {
    const { svg } = renderMap({
      paths: [{ ...path, dashed: true, faded: true }],
    });
    expect(svg.querySelector('[data-path="p"]')).toHaveClass("opacity-25");
    expect(svg.querySelector("polyline")).toHaveAttribute("stroke-dasharray");
  });

  it("draws a cone in the direction of the game", () => {
    const at = { x: 500, y: -500, layer: "default" };
    const { svg } = renderMap({
      cones: [
        { id: "north", at, yaw: 90, className: "fill-player-1" },
        { id: "pale", at, yaw: 0, className: "fill-player-1", faded: true },
        {
          id: "below",
          at: { ...at, layer: "lower" },
          yaw: 0,
          className: "fill-player-1",
        },
      ],
    });

    const cone = (id: string) => svg.querySelector(`[data-cone="${id}"]`)!;
    const [, x, y] = cone("north").getAttribute("d")!.split(/[ LA]/).slice(1);
    expect(Number(y)).toBeLessThan(500); // north is up
    expect(Number(x)).toBeLessThan(500);
    expect(cone("north")).toHaveClass("opacity-45");
    expect(cone("pale")).toHaveClass("opacity-15");
    expect(cone("below")).toHaveClass("opacity-15");
  });
});

describe("picking a place", () => {
  it("focuses the map and lets clicks through the markers", () => {
    const { svg } = renderMap({
      placing: "enemy",
      onMarkerMove: vi.fn(),
      markers: [marker("a", 100, -100, { muted: true, selected: true })],
    });

    expect(svg).toHaveFocus();
    expect(screen.getByRole("button", { name: "Marker a" })).toHaveClass(
      "pointer-events-none",
    );
    expect(svg.querySelector("[data-raised]")).toHaveClass(
      "pointer-events-none",
    );
  });

  it("takes the focus again for another thing to place", () => {
    const { svg, rerender } = renderMap({ placing: "path" });
    svg.blur();
    rerender(<RadarMap layers={single} placing="path" />);
    expect(svg).not.toHaveFocus();
    rerender(<RadarMap layers={single} placing="enemy" />);
    expect(svg).toHaveFocus();
  });

  it("does not need a radar", () => {
    render(<RadarMap layers={[]} placing="enemy" />);
    expect(screen.getByRole("status")).toBeInTheDocument();
  });

  it("works with the arrow keys and Enter", () => {
    const onMapClick = vi.fn();
    const { svg } = renderMap({ placing: "enemy", onMapClick });

    fireEvent.keyDown(svg, { key: "Enter" });
    expect(onMapClick).toHaveBeenLastCalledWith({
      x: 512,
      y: -512,
      layer: "default",
    });

    for (const key of ["ArrowRight", "ArrowRight", "ArrowUp"]) {
      fireEvent.keyDown(svg, { key });
    }
    fireEvent.keyDown(svg, { key: "Enter" });
    const { x, y } = onMapClick.mock.lastCall![0];
    expect(x).toBeCloseTo(512 + 2 * 20.48);
    expect(y).toBeCloseTo(-512 + 20.48);
    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
  });

  it("takes the view along and still zooms", () => {
    const { svg } = renderMap({ placing: "enemy" });

    fireEvent.keyDown(svg, { key: "+" });
    const [left] = viewBox(svg);
    for (let i = 0; i < 30; i++) {
      fireEvent.keyDown(svg, { key: "ArrowLeft" });
    }

    expect(viewBox(svg)[0]).toBeLessThan(left);
  });

  it("does not fail without a handler", () => {
    const { svg } = renderMap({ placing: "enemy" });
    fireEvent.keyDown(svg, { key: "Enter" });
    expect(svg).toBeInTheDocument();
  });
});

describe("drawing", () => {
  const down = (svg: Element, id: number, x: number, y: number) =>
    fireEvent.pointerDown(svg, { pointerId: id, clientX: x, clientY: y });
  const move = (svg: Element, id: number, x: number, y: number) =>
    fireEvent.pointerMove(svg, { pointerId: id, clientX: x, clientY: y });

  function renderDrawing() {
    const onDraw = vi.fn();
    const onMapClick = vi.fn();
    const drawing = { className: "stroke-player-1", maxPoints: 100, onDraw };
    const { svg } = renderMap({ placing: "enemy", drawing, onMapClick });
    return { svg, onDraw, onMapClick };
  }

  it("draws a line instead of moving the map", () => {
    const { svg, onDraw, onMapClick } = renderDrawing();

    down(svg, 1, 10, 10);
    move(svg, 1, 50, 10);
    move(svg, 1, 100, 10);
    move(svg, 1, 100, 900); // past the edge
    expect(svg.querySelectorAll("polyline")).toHaveLength(2);
    fireEvent.pointerUp(svg, { pointerId: 1 });
    fireEvent.click(svg, { clientX: 100, clientY: 500 });

    expect(onDraw).toHaveBeenCalledExactlyOnceWith([
      { x: 20, y: -20, layer: "default" },
      { x: 200, y: -20, layer: "default" },
      { x: 200, y: -1024, layer: "default" },
    ]);
    expect(onMapClick).not.toHaveBeenCalled();
    expect(viewBox(svg)).toEqual([0, 0, 1024, 1024]);
    expect(svg.querySelectorAll("polyline")).toHaveLength(0);
  });

  it("drops a line that the system cancels", () => {
    const { svg, onDraw } = renderDrawing();
    down(svg, 1, 10, 10);
    move(svg, 1, 50, 10);
    fireEvent.pointerCancel(svg, { pointerId: 1 });
    expect(onDraw).not.toHaveBeenCalled();
  });

  it("zooms with two fingers and draws nothing", () => {
    const { svg, onDraw } = renderDrawing();
    down(svg, 1, 200, 200);
    move(svg, 1, 220, 200);
    down(svg, 2, 300, 200);
    move(svg, 2, 400, 200);
    fireEvent.pointerUp(svg, { pointerId: 2 });
    move(svg, 1, 240, 200);
    fireEvent.pointerUp(svg, { pointerId: 1 });

    expect(viewBox(svg)[2]).toBeLessThan(1024);
    expect(onDraw).not.toHaveBeenCalled();
  });

  it("drops a line when drawing ends in the middle of it", () => {
    const onDraw = vi.fn();
    const drawing = { className: "stroke-player-1", maxPoints: 100, onDraw };
    const { svg, rerender } = renderMap({ drawing });
    down(svg, 1, 10, 10);
    move(svg, 1, 50, 10);
    rerender(<RadarMap layers={single} />);
    fireEvent.pointerUp(svg, { pointerId: 1 });
    expect(onDraw).not.toHaveBeenCalled();
  });
});
