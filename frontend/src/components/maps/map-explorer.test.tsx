import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import { MapExplorer } from "./map-explorer";

const radar = (name: string) => ({
  imagePath: `/radar/${name}.png`,
  width: 1024,
  height: 1024,
  originX: -1000,
  originY: 500,
  scale: 2,
});

const map = {
  name: "Nuke",
  layers: [
    {
      id: "1",
      slug: "default",
      name: "Upper",
      position: 1,
      radar: radar("nuke"),
    },
    {
      id: "2",
      slug: "lower",
      name: "Lower",
      position: 2,
      radar: radar("nuke_lower"),
    },
  ] satisfies MapLayer[],
};

function renderExplorer() {
  render(<MapExplorer map={map} />);
  const svg = screen.getByRole("application", { name: "Nuke radar" });
  svg.getBoundingClientRect = () =>
    ({
      left: 0,
      top: 0,
      width: 512,
      height: 512,
      right: 512,
      bottom: 512,
      x: 0,
      y: 0,
    }) as DOMRect;
  return svg;
}

describe("MapExplorer", () => {
  it("asks for a click before there is a marker", () => {
    renderExplorer();

    expect(screen.getByRole("status")).toHaveTextContent(
      "Click the map to place a marker.",
    );
    expect(
      screen.queryByRole("button", { name: /^Position/ }),
    ).not.toBeInTheDocument();
  });

  it("places a marker where the map was clicked", () => {
    const svg = renderExplorer();

    // the middle of the frame is the pixel (512, 512): x = -1000 + 512 * 2, y = 500 - 512 * 2
    fireEvent.click(svg, { clientX: 256, clientY: 256 });

    expect(
      screen.getByRole("button", { name: "Position 24, -524" }),
    ).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent(
      "Marker at 24, -524 (default)",
    );
  });

  it("selects the marker when it is clicked", () => {
    const svg = renderExplorer();
    fireEvent.click(svg, { clientX: 256, clientY: 256 });

    fireEvent.click(screen.getByRole("button", { name: "Position 24, -524" }));

    expect(screen.getByRole("status")).toHaveTextContent(
      "Selected marker at 24, -524 (default)",
    );
    expect(
      screen.getByRole("button", { name: "Position 24, -524" }),
    ).toHaveAttribute("aria-pressed", "true");
  });

  it("moves the marker and clears the selection with the next click", () => {
    const svg = renderExplorer();
    fireEvent.click(svg, { clientX: 256, clientY: 256 });
    fireEvent.click(screen.getByRole("button", { name: "Position 24, -524" }));

    fireEvent.click(svg, { clientX: 0, clientY: 0 });

    expect(screen.getAllByRole("button", { name: /^Position/ })).toHaveLength(
      1,
    );
    expect(screen.getByRole("status")).toHaveTextContent(
      "Marker at -1000, 500 (default)",
    );
  });
});
