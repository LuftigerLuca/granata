import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-shapes";
import type { StratPhase, StratPlan } from "@/lib/strats/schema";
import { phasePictures } from "./phase-pictures";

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
const nuke = {
  slug: "nuke",
  name: "Nuke",
  layers: [upper, layer("lower", "Lower")],
};
const at = (x: number, y: number, on = "default") => ({ x, y: -y, layer: on });
const empty: StratPhase = {
  id: "a",
  name: "",
  note: "",
  moves: [],
  throws: [],
  enemies: [],
  bomb: {},
};
const planOf = (phase: Partial<StratPhase>): StratPlan => ({
  players: [
    { slot: 1, name: "Entry" },
    { slot: 2, name: "" },
  ],
  phases: [{ ...empty, ...phase }],
});
const smoke = {
  id: "s",
  slot: 2,
  grenadeType: "smoke" as const,
  from: at(100, 100),
  to: at(200, 200),
};

function show(phase: Partial<StratPhase>, map = nuke, highlighted?: number) {
  const pictures = phasePictures({
    map,
    plan: planOf(phase),
    phase: 0,
    highlighted,
  });
  render(
    pictures.map(({ layer, picture }) => (
      <div key={layer.slug}>{picture(2)}</div>
    )),
  );
  return pictures.map(({ level }) => level);
}
const picture = (name: string) => screen.getByRole("img", { name });

describe("phasePictures", () => {
  it("shows every level that the phase uses", () => {
    expect(
      show({
        moves: [{ slot: 1, note: "", path: [at(1, 1), at(9, 9, "lower")] }],
      }),
    ).toEqual(["Upper", "Lower"]);

    const marker = '[data-marker="player 1"]';
    expect(
      picture("Nuke, Upper, 1. Phase 1").querySelector(marker),
    ).toHaveClass("opacity-50");
    expect(
      picture("Nuke, Lower, 1. Phase 1").querySelector(marker),
    ).not.toHaveClass("opacity-50");
  });

  it("shows only the level that is used, or the first one", () => {
    expect(
      show({ enemies: [{ id: "e", position: at(1, 1, "lower"), text: "" }] }),
    ).toEqual(["Lower"]);
    expect(show({})).toEqual(["Upper"]);
  });

  it("does not name the level of a map with only one", () => {
    expect(
      show({}, { slug: "mirage", name: "Mirage", layers: [upper] }),
    ).toEqual([undefined]);
    expect(picture("Mirage, 1. Phase 1")).toBeInTheDocument();
  });

  it("has nothing for a map without a radar", () => {
    const layers = [{ ...upper, radar: undefined }];
    expect(show({}, { slug: "new", name: "New", layers })).toEqual([]);
  });

  it("numbers the grenades and makes the other players pale", () => {
    show({ throws: [smoke] }, nuke, 1);

    const tag = document.querySelector('[data-marker="to s"] [data-count]')!;
    expect(tag).toHaveTextContent("2");
    expect(tag.querySelector("circle")).toHaveClass("fill-player-2");
    expect(document.querySelector('[data-marker="to s"]')).toHaveClass(
      "opacity-25",
    );
    expect(
      document.querySelector('[data-marker="from s"] [data-count]'),
    ).toBeNull();
    expect(document.querySelector("image")).toHaveAttribute(
      "href",
      "/default.png",
    );
  });
});
