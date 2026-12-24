import { describe, expect, it } from "vitest";
import vectors from "../../../../testdata/radar/vectors.json";
import { createTransform, selectLayer, toPixel, toWorld } from "./transform";

function closeTo(got: number, want: number) {
  return Math.abs(got - want) <= 1e-9 * Math.max(1, Math.abs(want));
}

describe("the shared vectors", () => {
  it("cover all eight maps", () => {
    expect(vectors.transforms).toHaveLength(8);
  });

  for (const tr of vectors.transforms) {
    const transform = createTransform(tr);
    for (const p of tr.points) {
      it(`${tr.name}: ${p.label}`, () => {
        // Forward: the same operations on the same doubles give identical results.
        expect(toPixel(transform, p.world)).toEqual(p.pixel);

        // Backward: a multiplication instead of a division, so allow the last bits to differ.
        const world = toWorld(transform, p.pixel);
        expect(closeTo(world.x, p.world.x)).toBe(true);
        expect(closeTo(world.y, p.world.y)).toBe(true);
      });
    }
  }

  for (const layers of vectors.layers) {
    const ranges = layers.ranges.map(({ min, max }) => ({
      altitudeMin: min,
      altitudeMax: max,
    }));
    for (const c of layers.cases) {
      it(`${layers.name}: ${c.why}`, () => {
        expect(selectLayer(ranges, c.z)).toBe(c.layer);
      });
    }
  }
});

describe("toPixel and toWorld", () => {
  it("map the corners of the image to the overview origin", () => {
    const t = createTransform({ originX: -3230, originY: 1713, scale: 5 });

    expect(toPixel(t, { x: -3230, y: 1713 })).toEqual({ x: 0, y: 0 });
    expect(toPixel(t, { x: -3230 + 1024 * 5, y: 1713 - 1024 * 5 })).toEqual({
      x: 1024,
      y: 1024,
    });
  });

  it("flip the y axis", () => {
    const t = createTransform({ originX: 0, originY: 0, scale: 1 });

    expect(toPixel(t, { x: 0, y: 10 }).y).toBeLessThan(
      toPixel(t, { x: 0, y: -10 }).y,
    );
    expect(toPixel(t, { x: -10, y: 0 }).x).toBeLessThan(
      toPixel(t, { x: 10, y: 0 }).x,
    );
  });

  it("are the inverse of each other for many positions", () => {
    const t = createTransform({ originX: -4831, originY: 1781, scale: 5.2 });
    // A small deterministic generator (mulberry32), so a failure is reproducible.
    let seed = 20261224;
    const random = () => {
      seed = (seed + 0x6d2b79f5) | 0;
      let r = Math.imul(seed ^ (seed >>> 15), 1 | seed);
      r = (r + Math.imul(r ^ (r >>> 7), 61 | r)) ^ r;
      return ((r ^ (r >>> 14)) >>> 0) / 4294967296;
    };

    for (let i = 0; i < 2000; i++) {
      const world = { x: random() * 16384 - 8192, y: random() * 16384 - 8192 };
      const back = toWorld(t, toPixel(t, world));
      expect(closeTo(back.x, world.x)).toBe(true);
      expect(closeTo(back.y, world.y)).toBe(true);

      const pixel = { x: random() * 1024, y: random() * 1024 };
      const again = toPixel(t, toWorld(t, pixel));
      expect(closeTo(again.x, pixel.x)).toBe(true);
      expect(closeTo(again.y, pixel.y)).toBe(true);
    }
  });
});

describe("createTransform", () => {
  it("returns the parameters", () => {
    expect(createTransform({ originX: 1, originY: 2, scale: 3 })).toEqual({
      originX: 1,
      originY: 2,
      scale: 3,
    });
  });

  it.each([
    ["zero", 0],
    ["negative", -5],
    ["NaN", Number.NaN],
    ["infinite", Number.POSITIVE_INFINITY],
  ])("rejects a scale that is %s", (_name, scale) => {
    expect(() => createTransform({ originX: 0, originY: 0, scale })).toThrow(
      RangeError,
    );
  });
});

describe("selectLayer", () => {
  it("is the first layer when no ranges are known", () => {
    expect(selectLayer([], 123)).toBe(0);
  });

  it("works with the layers of the API, which omit unknown bounds", () => {
    const layers = [
      { altitudeMin: -495, altitudeMax: 10000 },
      { altitudeMin: -10000, altitudeMax: -495 },
      {},
    ];

    expect(selectLayer(layers, -600)).toBe(1);
    expect(selectLayer(layers, -10001)).toBe(2);
  });
});
