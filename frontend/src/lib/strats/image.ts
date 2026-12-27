import { SIDES } from "@/lib/lineups/options";
import { phaseTitle, playerName } from "./plan";
import type { Strat, StratPlan } from "./schema";

// Draws a phase as an image. The browser does it on a canvas: first the radar, then the shapes
// on it, then the texts. An SVG with everything in it would be shorter, but the image of the
// radar can be missing from it in Safari, and fonts of the page are missing everywhere.

// Discord shows an image in a chat with at most about 550 x 350 pixels, about a third of this
// size. So the texts are large, and the format is the one of that preview.
const WIDTH = 1600;
const HEIGHT = 1024;
const PADDING = 32;
const TITLE = { size: 46, weight: 700 };
const TEXT = { size: 38, weight: 500 };
const LINE_HEIGHT = 1.2;
/** The radius of a marker, in pixels of the image. */
const MARKER_RADIUS = 28;
/** Lines are this much thicker than on the page. */
const STROKE_SCALE = 2;
const FADED = 0.4;

/** One layer of the map with what happens on it. */
export interface Picture {
  /** The address of the radar image. */
  radar: string;
  /** The name of the layer if the map has several. */
  level?: string;
  /** Renders the shapes; `scale` enlarges the markers. The element has to be in the document. */
  render: (scale: number) => SVGSVGElement;
}

interface PhaseImage {
  strat: Pick<Strat, "name" | "side">;
  mapName: string;
  plan: StratPlan;
  /** The index of the phase. */
  phase: number;
  highlighted?: number;
  pictures: Picture[];
}

/** A part of a file name from any text: only a to z, digits and hyphens. */
const slug = (text: string) =>
  text
    .replaceAll("ß", "ss")
    .normalize("NFKD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .slice(0, 60)
    .replace(/^-|-$/g, "");

/** The name of the file for a phase, e.g. "mid-split-phase-2-execute.png". */
export function imageFileName(name: string, plan: StratPlan, index: number) {
  const { name: phase } = plan.phases[index];
  const parts = [slug(name) || "strat", `phase-${index + 1}`, slug(phase)];
  return `${parts.filter(Boolean).join("-")}.png`;
}

/** Breaks a text into lines that fit. What does not fit into the last line is cut off. */
export function wrapText(
  measure: (text: string) => number,
  text: string,
  width: number,
  maxLines: number,
): string[] {
  const lines: string[] = [];
  let rest = Array.from(text.trim().replace(/\s+/g, " "));
  while (measure(rest.join("")) > width) {
    const last = lines.length === maxLines - 1;
    let end = rest.length - 1;
    while (
      end > 1 &&
      measure(rest.slice(0, end).join("") + (last ? "…" : "")) > width
    ) {
      end--;
    }
    if (last) {
      return [...lines, `${rest.slice(0, end).join("").trimEnd()}…`];
    }
    // The space after the last word that fits, if there is one.
    const space = rest.lastIndexOf(" ", end);
    const cut = space > 0 ? space : end;
    lines.push(rest.slice(0, cut).join(""));
    rest = rest.slice(space > 0 ? cut + 1 : cut);
  }
  return [...lines, rest.join("")];
}

function loadImage(src: string) {
  return new Promise<HTMLImageElement>((resolve, reject) => {
    const image = new Image();
    image.onload = () => resolve(image);
    image.onerror = () => reject(new Error("An image could not be loaded."));
    image.src = src;
  });
}

/** The styles that the shapes get from classes, which an image does not know. */
const STYLES = ["fill", "stroke", "opacity", "font-weight"];

/** The shapes of a picture without the radar, as the address of an image of the given size. */
export function shapesUrl(svg: SVGSVGElement, size: number) {
  const copy = svg.cloneNode(true) as SVGSVGElement;
  const originals = svg.querySelectorAll("*");
  copy.querySelectorAll("*").forEach((element, i) => {
    const style = getComputedStyle(originals[i]);
    element.removeAttribute("class");
    element.setAttribute(
      "style",
      STYLES.map((name) => `${name}:${style.getPropertyValue(name)}`).join(";"),
    );
    for (const name of ["stroke-width", "stroke-dasharray"]) {
      const value = element.getAttribute(name);
      if (value) {
        const scaled = value.split(" ").map((v) => Number(v) * STROKE_SCALE);
        element.setAttribute(name, scaled.join(" "));
      }
    }
  });
  copy.querySelector("[data-radar]")!.remove();
  copy.removeAttribute("class");
  // An image has no use for the label, and a name can have characters that XML does not allow.
  copy.removeAttribute("aria-label");
  copy.setAttribute("style", "font-family:sans-serif");
  // Firefox does not draw an SVG without a size.
  copy.setAttribute("width", String(size));
  copy.setAttribute("height", String(size));
  const xml = new XMLSerializer().serializeToString(copy);
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(xml)}`;
}

/** Draws a phase with its players as a PNG. Fails if the browser cannot do it. */
export async function drawPhase({
  strat,
  mapName,
  plan,
  phase,
  highlighted,
  pictures,
}: PhaseImage): Promise<Blob> {
  const canvas = document.createElement("canvas");
  canvas.width = WIDTH;
  canvas.height = HEIGHT;
  const context = canvas.getContext("2d")!;
  const theme = getComputedStyle(document.documentElement);
  const color = (name: string) => theme.getPropertyValue(`--${name}`).trim();
  const { fontFamily } = getComputedStyle(document.body);
  const setFont = ({ size, weight }: typeof TEXT) => {
    context.font = `${weight} ${size}px ${fontFamily}`;
  };
  const measure = (text: string) => context.measureText(text).width;

  context.fillStyle = color("background");
  context.fillRect(0, 0, WIDTH, HEIGHT);
  context.textBaseline = "middle";

  // One map has the texts next to it. Several are side by side with the texts below.
  const single = pictures.length === 1;
  const side = single ? HEIGHT : WIDTH / pictures.length;
  // Before anything is awaited, because the page can change in the meantime.
  const sources = pictures.map(({ radar, level, render }) => ({
    radar,
    level,
    shapes: shapesUrl(render((MARKER_RADIUS * 64) / side), side),
  }));
  for (const [i, { radar, level, shapes }] of sources.entries()) {
    const x = i * side;
    context.fillStyle = color("radar");
    context.fillRect(x, 0, side, side);
    for (const src of [radar, shapes]) {
      context.drawImage(await loadImage(src), x, 0, side, side);
    }
    if (level) {
      setFont(TEXT);
      context.fillStyle = color("foreground");
      context.fillText(level, x + PADDING, PADDING + TEXT.size / 2);
    }
  }

  const left = (single ? side : 0) + PADDING;
  const width = WIDTH - PADDING - left;
  let y = single ? PADDING : side + PADDING / 2;
  /** Writes a text and returns the height that it takes. */
  const write = (
    text: string,
    style: typeof TEXT,
    at: { x: number; y: number; width: number; lines: number },
  ) => {
    setFont(style);
    const height = style.size * LINE_HEIGHT;
    const lines = wrapText(measure, text, at.width, at.lines);
    lines.forEach((line, i) =>
      context.fillText(line, at.x, at.y + height * (i + 0.5)),
    );
    return lines.length * height;
  };

  context.fillStyle = color("foreground");
  const lines = single ? 3 : 1;
  y += write(strat.name, TITLE, { x: left, y, width, lines });
  y += single ? PADDING / 2 : 0;
  context.fillStyle = color("muted-foreground");
  const place = `${mapName} · ${SIDES[strat.side]}`;
  if (single) {
    y += write(place, TEXT, { x: left, y, width, lines: 1 });
    context.fillStyle = color("primary");
    y += write(phaseTitle(plan, phase), TEXT, { x: left, y, width, lines });
    y += PADDING / 2;
  } else {
    // The phase comes first, because the end is cut off.
    const text = `${phaseTitle(plan, phase)} · ${place}`;
    y += write(text, TEXT, { x: left, y, width, lines });
  }

  const columns = single ? 1 : 3;
  const cell = width / columns;
  const radius = TEXT.size * 0.55;
  const indent = radius * 2 + 14;
  let rowHeight = 0;
  plan.players.forEach((player, i) => {
    const column = i % columns;
    if (column === 0) {
      y += rowHeight;
      rowHeight = 0;
    }
    const x = left + column * cell;
    const faded = highlighted !== undefined && highlighted !== player.slot;
    context.globalAlpha = faded ? FADED : 1;
    const middle = y + (TEXT.size * LINE_HEIGHT) / 2;
    context.fillStyle = color(`player-${player.slot}`);
    context.beginPath();
    context.arc(x + radius, middle, radius, 0, Math.PI * 2);
    context.fill();
    context.fillStyle = "black";
    setFont({ size: TEXT.size * 0.75, weight: 700 });
    context.textAlign = "center";
    context.fillText(String(player.slot), x + radius, middle);
    context.textAlign = "left";
    context.fillStyle = color("foreground");
    const height = write(playerName(player), TEXT, {
      x: x + indent,
      y,
      width: cell - indent - 14,
      lines: single ? 2 : 1,
    });
    rowHeight = Math.max(rowHeight, height + (single ? 8 : 0));
  });

  return new Promise((resolve, reject) =>
    canvas.toBlob(
      (blob) =>
        blob ? resolve(blob) : reject(new Error("There is no image.")),
      "image/png",
    ),
  );
}
