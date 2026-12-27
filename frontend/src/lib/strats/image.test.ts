import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { drawPhase, imageFileName, shapesUrl, wrapText } from "./image";
import type { StratPlan } from "./schema";

const phase = {
  id: "a",
  name: "Execute",
  note: "",
  moves: [],
  throws: [],
  enemies: [],
  bomb: {},
};
const plan: StratPlan = {
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "" },
    { slot: 3, name: "Lurk" },
    { slot: 4, name: "AWP" },
  ],
  phases: [phase, { ...phase, id: "b", name: " " }],
};

/** A picture as RadarPicture renders it. */
function picture() {
  const host = document.createElement("div");
  host.innerHTML = `<svg class="block" viewBox="0 0 1024 1024">
    <g data-radar=""><image href="/radar/nuke.png"/></g>
    <line class="a" style="stroke: red" stroke-width="3" stroke-dasharray="2 7"/>
  </svg>`;
  document.body.append(host);
  return host.querySelector("svg")!;
}

afterEach(() => {
  document.body.innerHTML = "";
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("imageFileName", () => {
  it.each([
    ["Mid Split", 0, "mid-split-phase-1-execute.png"],
    ["Größe: A/B?\\ ñ", 0, "grosse-a-b-n-phase-1-execute.png"],
    ["Mid", 1, "mid-phase-2.png"],
    ["../штурм", 1, "strat-phase-2.png"],
  ])("names the strat %j and the phase", (name, index, expected) => {
    expect(imageFileName(name, plan, index)).toBe(expected);
  });

  it("limits the length", () => {
    expect(imageFileName(`${"a".repeat(59)} b`, plan, 1)).toBe(
      `${"a".repeat(59)}-phase-2.png`,
    );
  });
});

describe("wrapText", () => {
  // Every character is one wide.
  const wrap = (text: string, width: number, lines: number) =>
    wrapText((t) => Array.from(t).length, text, width, lines);

  it("breaks between words", () => {
    expect(wrap("  take \n mid now ", 8, 3)).toEqual(["take mid", "now"]);
    expect(wrap("fits", 8, 1)).toEqual(["fits"]);
  });

  it("breaks a word that is too long for a line", () => {
    expect(wrap("abcdefgh", 3, 3)).toEqual(["abc", "def", "gh"]);
  });

  it("cuts off what does not fit", () => {
    expect(wrap("take mid now", 8, 1)).toEqual(["take mi…"]);
    expect(wrap("take mid now faster", 8, 2)).toEqual(["take mid", "now fas…"]);
    expect(wrap("take mid", 6, 1)).toEqual(["take…"]);
  });

  it("does not loop when not even one character fits", () => {
    expect(wrap("abc", 0, 2)).toEqual(["a", "b…"]);
  });
});

it("shapesUrl keeps the look of the shapes and leaves out the radar", () => {
  const svg = picture();
  svg.setAttribute("aria-label", "Pasted\u000bname");
  const xml = decodeURIComponent(
    shapesUrl(svg, 800).split(",").slice(1).join(),
  );
  // Parsed as HTML, because the matchers only know elements of this document type.
  const host = document.createElement("div");
  host.innerHTML = xml;
  const copy = host.querySelector("svg")!;
  const line = copy.querySelector("line")!;

  expect(copy).toHaveAttribute("width", "800");
  expect(copy).toHaveAttribute("height", "800");
  expect(copy.querySelector("image")).toBeNull();
  // XML does not allow every character of a name.
  expect(copy).not.toHaveAttribute("aria-label");
  expect(line).not.toHaveAttribute("class");
  expect(line.getAttribute("style")).toContain("stroke:");
  expect(line).toHaveAttribute("stroke-width", "6");
  expect(line).toHaveAttribute("stroke-dasharray", "4 14");
  // The original stays.
  expect(svg.querySelector("image")).not.toBeNull();
});

describe("drawPhase", () => {
  let texts: { text: string; alpha: number }[];
  let images: { src: string; x: number; size: number }[];
  let blob: Blob | null;

  beforeEach(() => {
    texts = [];
    images = [];
    blob = new Blob(["png"]);
    const context = {
      globalAlpha: 1,
      measureText: (text: string) => ({ width: text.length * 20 }),
      fillRect: vi.fn(),
      beginPath: vi.fn(),
      arc: vi.fn(),
      fill: vi.fn(),
      fillText(text: string) {
        texts.push({ text, alpha: this.globalAlpha });
      },
      drawImage: ({ src }: { src: string }, x: number, _: 0, size: number) =>
        images.push({ src: src.slice(0, 18), x, size }),
    };
    vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(
      context as unknown as null,
    );
    vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation((done) =>
      done(blob),
    );
    vi.stubGlobal(
      "Image",
      class {
        onload = () => {};
        onerror = () => {};
        #src = "";
        get src() {
          return this.#src;
        }
        set src(value: string) {
          this.#src = value;
          queueMicrotask(value === "/broken.png" ? this.onerror : this.onload);
        }
      },
    );
  });

  const render = vi.fn<(scale: number) => SVGSVGElement>(picture);
  const image = {
    strat: { name: "Mid split", side: "t" as const },
    mapName: "Nuke",
    plan,
    phase: 0,
    pictures: [{ radar: "/upper.png", render }],
  };
  const written = () => texts.map(({ text }) => text);

  it("draws one map with the texts next to it", async () => {
    await expect(drawPhase(image)).resolves.toBe(blob);

    expect(images).toEqual([
      { src: "/upper.png", x: 0, size: 1024 },
      { src: "data:image/svg+xml", x: 0, size: 1024 },
    ]);
    expect(render).toHaveBeenLastCalledWith(1.75);
    expect(written()).toEqual([
      "Mid split",
      "Nuke · T",
      "1. Execute",
      ...["1", "Entry", "2", "Player 2", "3", "Lurk", "4", "AWP"],
    ]);
    expect(texts.every(({ alpha }) => alpha === 1)).toBe(true);
  });

  it("draws several levels side by side and makes the other players pale", async () => {
    await drawPhase({
      ...image,
      highlighted: 2,
      pictures: [
        { radar: "/upper.png", level: "Upper", render },
        { radar: "/lower.png", level: "Lower", render },
      ],
    });

    expect(images.map(({ x, size }) => [x, size])).toEqual([
      [0, 800],
      [0, 800],
      [800, 800],
      [800, 800],
    ]);
    expect(written().slice(0, 4)).toEqual([
      "Upper",
      "Lower",
      "Mid split",
      "1. Execute · Nuke · T",
    ]);
    const alpha = (name: string) => texts.find((t) => t.text === name)!.alpha;
    expect(alpha("Player 2")).toBe(1);
    expect(alpha("Entry")).toBeLessThan(1);
  });

  it("fails when an image is missing or the browser returns none", async () => {
    await expect(
      drawPhase({ ...image, pictures: [{ radar: "/broken.png", render }] }),
    ).rejects.toThrow("could not be loaded");
    blob = null;
    await expect(drawPhase(image)).rejects.toThrow("no image");
  });
});
