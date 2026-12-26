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
