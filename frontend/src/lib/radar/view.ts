import type { Point } from "./transform";

/** The radar images are square, 1024 pixels on each side. */
export const IMAGE_SIZE = 1024;
/** The smallest window onto the image, which is a zoom of 8. */
export const MIN_VIEW_SIZE = IMAGE_SIZE / 8;

/**
 * The part of the radar image that is shown: a square window in image pixels.
 * Zoom and pan only change this window, the image itself stays as it is.
 */
export interface View {
  x: number;
  y: number;
  size: number;
}

/** The pixel rectangle of the element that shows the view. */
export interface Frame {
  left: number;
  top: number;
  width: number;
  height: number;
}

export const FULL_VIEW: View = { x: 0, y: 0, size: IMAGE_SIZE };

const clamp = (value: number, min: number, max: number) =>
  Math.min(max, Math.max(min, value));

/** Keeps the window inside the image and its size between the limits. */
export function clampView(view: View): View {
  const size = clamp(view.size, MIN_VIEW_SIZE, IMAGE_SIZE);
  return {
    size,
    x: clamp(view.x, 0, IMAGE_SIZE - size),
    y: clamp(view.y, 0, IMAGE_SIZE - size),
  };
}

/** 1 shows the whole image, 8 the smallest window. */
export function zoomLevel(view: View): number {
  return IMAGE_SIZE / view.size;
}

/**
 * Zooms by `factor` (above 1 zooms in) and keeps the image pixel `focus` at the
 * same place on the screen, so the point under the mouse or between the fingers
 * stays where it is.
 */
export function zoomAt(view: View, factor: number, focus: Point): View {
  const size = clamp(view.size / factor, MIN_VIEW_SIZE, IMAGE_SIZE);
  const ratio = size / view.size;
  return clampView({
    size,
    x: focus.x - (focus.x - view.x) * ratio,
    y: focus.y - (focus.y - view.y) * ratio,
  });
}

/** Moves the window by an amount of image pixels. */
export function panBy(view: View, dx: number, dy: number): View {
  return clampView({ ...view, x: view.x + dx, y: view.y + dy });
}

/** The image pixel under a point of the screen. */
export function clientToPixel(
  view: View,
  frame: Frame,
  clientX: number,
  clientY: number,
): Point {
  return {
    x: view.x + ((clientX - frame.left) / frame.width) * view.size,
    y: view.y + ((clientY - frame.top) / frame.height) * view.size,
  };
}

/** The closest point on the image, for something that is dragged past its edge. */
export function clampToImage(p: Point): Point {
  return { x: clamp(p.x, 0, IMAGE_SIZE), y: clamp(p.y, 0, IMAGE_SIZE) };
}

/** The screen distance as image pixels, for dragging. */
export function screenToImageDelta(
  view: View,
  frame: Frame,
  dx: number,
  dy: number,
): Point {
  return {
    x: (dx / frame.width) * view.size,
    y: (dy / frame.height) * view.size,
  };
}

/** The view moved just as far as needed to show the point. */
export function reveal(view: View, p: Point): View {
  return clampView({
    ...view,
    x: clamp(view.x, p.x - view.size, p.x),
    y: clamp(view.y, p.y - view.size, p.y),
  });
}

/** The closest point that the view shows. */
export function clampToView(view: View, p: Point): Point {
  return {
    x: clamp(p.x, view.x, view.x + view.size),
    y: clamp(p.y, view.y, view.y + view.size),
  };
}
