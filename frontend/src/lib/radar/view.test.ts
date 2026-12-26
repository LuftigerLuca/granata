import { describe, expect, it } from "vitest";
import {
  clampToView,
  clampView,
  clientToPixel,
  FULL_VIEW,
  IMAGE_SIZE,
  MIN_VIEW_SIZE,
  panBy,
  reveal,
  screenToImageDelta,
  zoomAt,
  zoomLevel,
} from "./view";

const frame = { left: 100, top: 50, width: 512, height: 512 };

describe("clampView", () => {
  it("keeps a valid view as it is", () => {
    expect(clampView({ x: 100, y: 200, size: 512 })).toEqual({
      x: 100,
      y: 200,
      size: 512,
    });
  });

  it("limits the size", () => {
    expect(clampView({ x: 0, y: 0, size: 5000 }).size).toBe(IMAGE_SIZE);
    expect(clampView({ x: 0, y: 0, size: 1 }).size).toBe(MIN_VIEW_SIZE);
  });

  it("keeps the window inside the image", () => {
    expect(clampView({ x: -50, y: 2000, size: 256 })).toEqual({
      x: 0,
      y: IMAGE_SIZE - 256,
      size: 256,
    });
  });
});

describe("zoomLevel", () => {
  it("is 1 for the whole image and 8 for the smallest window", () => {
    expect(zoomLevel(FULL_VIEW)).toBe(1);
    expect(zoomLevel({ x: 0, y: 0, size: MIN_VIEW_SIZE })).toBe(8);
  });
});

describe("zoomAt", () => {
  it("zooms in on the focus and keeps it at the same place", () => {
    const focus = { x: 600, y: 300 };
    const zoomed = zoomAt(FULL_VIEW, 2, focus);

    expect(zoomed.size).toBe(512);
    // the focus sits at the same fraction of the window as before
    expect((focus.x - zoomed.x) / zoomed.size).toBeCloseTo(600 / 1024, 10);
    expect((focus.y - zoomed.y) / zoomed.size).toBeCloseTo(300 / 1024, 10);
  });

  it("stops at the maximum zoom", () => {
    let view = FULL_VIEW;
    for (let i = 0; i < 20; i++) view = zoomAt(view, 2, { x: 500, y: 500 });
    expect(view.size).toBe(MIN_VIEW_SIZE);
  });

  it("zooming out returns to the whole image and never beyond it", () => {
    const zoomedIn = zoomAt(FULL_VIEW, 4, { x: 900, y: 900 });
    expect(zoomAt(zoomedIn, 0.1, { x: 900, y: 900 })).toEqual(FULL_VIEW);
  });

  it("keeps the window inside the image when the focus is in a corner", () => {
    const zoomed = zoomAt(FULL_VIEW, 8, { x: 1024, y: 1024 });
    expect(zoomed).toEqual({
      x: IMAGE_SIZE - MIN_VIEW_SIZE,
      y: IMAGE_SIZE - MIN_VIEW_SIZE,
      size: MIN_VIEW_SIZE,
    });
  });
});

describe("panBy", () => {
  it("moves the window", () => {
    expect(panBy({ x: 100, y: 100, size: 256 }, 30, -20)).toEqual({
      x: 130,
      y: 80,
      size: 256,
    });
  });

  it("stops at the edges of the image", () => {
    expect(panBy({ x: 10, y: 10, size: 256 }, -500, -500)).toEqual({
      x: 0,
      y: 0,
      size: 256,
    });
    expect(panBy({ x: 700, y: 700, size: 256 }, 500, 500)).toEqual({
      x: 768,
      y: 768,
      size: 256,
    });
  });

  it("cannot move the whole image", () => {
    expect(panBy(FULL_VIEW, 100, 100)).toEqual(FULL_VIEW);
  });
});

describe("clientToPixel", () => {
  it("maps the corners and the middle of the frame", () => {
    expect(clientToPixel(FULL_VIEW, frame, 100, 50)).toEqual({ x: 0, y: 0 });
    expect(clientToPixel(FULL_VIEW, frame, 612, 562)).toEqual({
      x: 1024,
      y: 1024,
    });
    expect(clientToPixel(FULL_VIEW, frame, 356, 306)).toEqual({
      x: 512,
      y: 512,
    });
  });

  it("takes the window into account", () => {
    const view = { x: 256, y: 512, size: 256 };
    expect(clientToPixel(view, frame, 100, 50)).toEqual({ x: 256, y: 512 });
    expect(clientToPixel(view, frame, 612, 562)).toEqual({ x: 512, y: 768 });
  });
});

describe("screenToImageDelta", () => {
  it("converts a drag distance to image pixels", () => {
    expect(screenToImageDelta(FULL_VIEW, frame, 256, 128)).toEqual({
      x: 512,
      y: 256,
    });
    expect(
      screenToImageDelta({ x: 0, y: 0, size: 256 }, frame, 256, 128),
    ).toEqual({ x: 128, y: 64 });
  });
});

describe("a point and the view", () => {
  const view = { x: 100, y: 100, size: 200 };

  it("moves the view just far enough to show the point", () => {
    expect(reveal(view, { x: 150, y: 150 })).toEqual(view);
    expect(reveal(view, { x: 320, y: 90 })).toEqual({
      x: 120,
      y: 90,
      size: 200,
    });
  });

  it("finds the closest point that the view shows", () => {
    expect(clampToView(view, { x: 320, y: 90 })).toEqual({ x: 300, y: 100 });
  });
});
