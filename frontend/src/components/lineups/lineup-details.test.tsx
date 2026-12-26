import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { Lineup } from "@/lib/lineups/schema";
import { LineupDetails } from "./lineup-details";

const layer = (slug: string, name: string): MapLayer => ({
  id: slug,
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
});
const nuke = {
  name: "Nuke",
  layers: [layer("default", "Upper"), layer("lower", "Lower")],
};
const mirage = { name: "Mirage", layers: [layer("default", "Default")] };

const lineup: Lineup = {
  id: "7",
  map: "nuke",
  throwLayer: "lower",
  targetLayer: "default",
  title: "Vent smoke",
  description: "Aim at the pipe.\nThen jump.",
  grenadeType: "molotov",
  side: "ct",
  technique: "run_jump",
  strength: "both_clicks",
  throw: { x: 100, y: -200, z: -600 },
  target: { x: 300.5, y: -400 },
  pitch: -12.5,
  yaw: 90,
  tags: ["b-site", "retake"],
  media: [{ id: "a" }, { id: "b" }],
  createdAt: "2026-12-25T00:00:00Z",
  updatedAt: "2026-12-25T00:00:00Z",
};

const fact = (term: string) =>
  screen.getByText(term, { selector: "dt" }).nextElementSibling;

describe("LineupDetails", () => {
  it("shows how the grenade is thrown", () => {
    render(<LineupDetails lineup={lineup} map={nuke} />);

    expect(fact("Grenade")).toHaveTextContent("Molotov");
    expect(fact("Side")).toHaveTextContent("CT");
    expect(fact("Technique")).toHaveTextContent("Running jump throw");
    expect(fact("Throw strength")).toHaveTextContent("Both clicks (medium)");
    expect(fact("Pitch")).toHaveTextContent("-12.5°");
    expect(fact("Yaw")).toHaveTextContent("90°");
    expect(fact("Throw position")).toHaveTextContent("100, -200, -600 (Lower)");
    // an unknown altitude is left out
    expect(fact("Target")).toHaveTextContent("300.5, -400 (Upper)");
    expect(
      within(screen.getByRole("list", { name: "Tags" }))
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual(["b-site", "retake"]);
    expect(screen.getByText(/Aim at the pipe/)).toHaveClass(
      "whitespace-pre-line",
    );
  });

  it("starts the map on the level of the throw and draws the flight path", async () => {
    render(<LineupDetails lineup={lineup} map={nuke} />);
    const svg = screen.getByRole("application", { name: "Nuke radar" });

    expect(svg.querySelector("image")).toHaveAttribute(
      "href",
      "/radar/lower.png",
    );
    expect(svg.querySelector('[data-marker="throw"]')).toBeInTheDocument();
    expect(svg.querySelector('[data-marker="target"]')).not.toBeInTheDocument();
    const line = svg.querySelector("[data-line]")!;
    expect(
      ["x1", "y1", "x2", "y2"].map((name) => line.getAttribute(name)),
    ).toEqual(["100", "200", "300.5", "400"]);

    await userEvent.click(screen.getByRole("tab", { name: "Upper" }));
    expect(svg.querySelector('[data-marker="target"]')).toBeInTheDocument();
  });

  it("shows the screenshots and links to their full size", () => {
    render(<LineupDetails lineup={lineup} map={nuke} />);

    const shots = screen.getAllByRole("img", { name: /^Screenshot/ });
    expect(shots.map((img) => img.getAttribute("src"))).toEqual([
      "/api/lineups/7/media/a",
      "/api/lineups/7/media/b",
    ]);
    expect(shots[0].closest("a")).toHaveAttribute(
      "href",
      "/api/lineups/7/media/a",
    );
  });

  it("names the origin of a copy", () => {
    const { rerender } = render(<LineupDetails lineup={lineup} map={nuke} />);
    expect(screen.queryByText("Copied from")).toBeNull();

    rerender(
      <LineupDetails lineup={{ ...lineup, copiedFrom: "alice" }} map={nuke} />,
    );
    expect(fact("Copied from")).toHaveTextContent("alice");
  });

  it("reads the screenshots of a shared lineup through the share", () => {
    const shared = { map: mirage, sharedPath: "/shared/sets/abc" };
    const { rerender } = render(
      <LineupDetails
        lineup={{ ...lineup, throwLayer: "default" }}
        {...shared}
      />,
    );

    expect(
      screen.getAllByRole("img", { name: /^Screenshot/ })[0],
    ).toHaveAttribute("src", "/api/shared/sets/abc/media/a");

    rerender(
      <LineupDetails
        lineup={{ ...lineup, throwLayer: "default", media: [] }}
        {...shared}
      />,
    );
    expect(screen.getByText("There are no screenshots.")).toBeVisible();
  });

  it("names the owner when it is somebody else", () => {
    render(
      <LineupDetails
        lineup={{
          ...lineup,
          throwLayer: "default",
          owner: "bobby",
          media: [],
        }}
        map={mirage}
      />,
    );

    expect(fact("Owner")).toHaveTextContent("bobby");
    expect(screen.getByText("There are no screenshots.")).toBeVisible();
  });

  it("leaves out what the lineup does not have", () => {
    render(
      <LineupDetails
        lineup={{
          ...lineup,
          throwLayer: "default",
          description: "",
          tags: [],
          media: [],
        }}
        map={mirage}
      />,
    );

    expect(screen.getByText(/There are no screenshots yet/)).toBeVisible();
    expect(screen.queryByRole("img", { name: /^Screenshot/ })).toBeNull();
    expect(screen.queryByRole("list", { name: "Tags" })).toBeNull();
    // a map with one level does not name it
    expect(fact("Target")).toHaveTextContent(/^300\.5, -400$/);
  });
});
