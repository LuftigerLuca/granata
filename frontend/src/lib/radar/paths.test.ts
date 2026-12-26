import { describe, expect, it } from "vitest";
import { simplifyStroke, splitByLayer } from "./paths";

const at = (x: number, layer = "upper") => ({ x, y: 0, layer });

describe("splitByLayer", () => {
  it("is empty for a single point", () => {
    expect(splitByLayer([at(1)], "upper")).toEqual([]);
  });

  it("shows a step between two layers on both", () => {
    const path = [at(1), at(2), at(3, "lower"), at(4, "lower"), at(5, "lower")];

    expect(splitByLayer(path, "upper")).toEqual([
      { shown: true, points: path.slice(0, 3) },
      { shown: false, points: path.slice(2) },
    ]);
    expect(splitByLayer(path, "lower")).toEqual([
      { shown: false, points: path.slice(0, 2) },
      { shown: true, points: path.slice(1) },
    ]);
  });
});

describe("simplifyStroke", () => {
  it("leaves out what is on a straight line and keeps the corners", () => {
    const corner = [0, 5, 10].map((x) => ({ x, y: 0 }));
    const down = [5, 10].map((y) => ({ x: 10, y }));

    expect(simplifyStroke([...corner, ...down], 1, 100)).toEqual([
      { x: 0, y: 0 },
      { x: 10, y: 0 },
      { x: 10, y: 10 },
    ]);
  });

  it("keeps the way of a line that ends where it began", () => {
    const loop = [
      { x: 0, y: 0 },
      { x: 10, y: 0 },
      { x: 0, y: 0 },
    ];
    expect(simplifyStroke(loop, 1, 100)).toEqual(loop);
  });

  it("gets coarser until the line has few enough points", () => {
    const zigzag = Array.from({ length: 50 }, (_, i) => ({
      x: i * 10,
      y: (i % 2) * 5,
    }));

    expect(simplifyStroke(zigzag, 1, 100)).toHaveLength(50);
    expect(simplifyStroke(zigzag, 1, 10).length).toBeLessThanOrEqual(10);
  });
});
