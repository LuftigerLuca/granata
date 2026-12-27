import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MapLayer } from "@/components/radar-map/radar-map";
import type { Lineup } from "@/lib/lineups/schema";

const post = vi.fn();
const put = vi.fn();
const push = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post, PUT: put }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ push, refresh }) }));

import { LineupForm } from "./lineup-form";

// The origin is (0, 0) and the scale 1: with a frame of 1024 pixels the game
// position of a click at (x, y) is (x, -y).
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
const mirage = {
  slug: "mirage",
  name: "Mirage",
  layers: [layer("default", "Default")],
};
const nuke = {
  slug: "nuke",
  name: "Nuke",
  layers: [layer("default", "Upper"), layer("lower", "Lower")],
};

const stored: Lineup = {
  id: "7",
  map: "nuke",
  throwLayer: "default",
  targetLayer: "lower",
  title: "Vent smoke",
  description: "Jump throw.",
  grenadeType: "smoke",
  side: "t",
  technique: "jump",
  strength: "left_click",
  throw: { x: 100, y: -200, z: 10 },
  target: { x: 300, y: -400, z: -600 },
  pitch: -12.5,
  yaw: 90,
  tags: ["b-site"],
  media: [],
  editable: true,
  createdAt: "2026-12-25T00:00:00Z",
  updatedAt: "2026-12-25T00:00:00Z",
};

beforeEach(() => vi.clearAllMocks());

function renderForm(props: Parameters<typeof LineupForm>[0]) {
  render(<LineupForm {...props} />);
  const svg = screen.getByRole("application");
  svg.getBoundingClientRect = () =>
    ({ left: 0, top: 0, width: 1024, height: 1024 }) as DOMRect;
  return svg;
}

const clickMap = (svg: Element, x: number, y: number) =>
  fireEvent.click(svg, { clientX: x, clientY: y });
const field = (group: string, label: string) =>
  within(screen.getByRole("group", { name: group })).getByLabelText(label);
const picker = (name: string) =>
  within(
    screen.getByRole("group", { name: "A click on the map sets" }),
  ).getByRole("button", { name });
const marker = (name: string) =>
  within(screen.getByRole("application")).queryByRole("button", { name });
const submit = (name = "Create lineup") =>
  userEvent.click(screen.getByRole("button", { name }));

describe("a new lineup", () => {
  it("is created from clicks on the map and the fields", async () => {
    post.mockResolvedValue({ data: stored, response: { ok: true } });
    const user = userEvent.setup();
    const svg = renderForm({ map: mirage });

    expect(marker("Throw position")).not.toBeInTheDocument();
    clickMap(svg, 100, 200);
    expect(picker("Target")).toHaveAttribute("aria-pressed", "true");
    clickMap(svg, 300.26, 400);
    expect(svg.querySelector("[data-line]")).toBeInTheDocument();
    await user.type(screen.getByLabelText("Title"), "Window smoke");
    await user.selectOptions(screen.getByLabelText("Grenade"), "Molotov");
    await user.selectOptions(screen.getByLabelText("Side"), "CT");
    await user.selectOptions(screen.getByLabelText("Technique"), "Jump throw");
    await user.selectOptions(
      screen.getByLabelText("Throw strength"),
      "Right click (short)",
    );
    await user.type(screen.getByLabelText("Pitch"), "-12.5");
    await user.type(screen.getByLabelText("Yaw"), "90");
    await user.type(screen.getByLabelText("Tags"), "Retake, b-site");
    await user.type(screen.getByLabelText("Description"), "Aim high.");
    await submit();

    await waitFor(() => expect(push).toHaveBeenCalledWith("/lineups/7/edit"));
    expect(refresh).toHaveBeenCalled();
    expect(post).toHaveBeenCalledWith("/lineups", {
      body: {
        map: "mirage",
        throwLayer: "default",
        targetLayer: "default",
        title: "Window smoke",
        description: "Aim high.",
        grenadeType: "molotov",
        side: "ct",
        technique: "jump",
        strength: "right_click",
        throw: { x: 100, y: -200, z: undefined },
        target: { x: 300.3, y: -400, z: undefined },
        pitch: -12.5,
        yaw: 90,
        tags: ["retake", "b-site"],
      },
    });
    // the page stays alive in the background, so the next lineup must start empty
    expect(screen.getByLabelText("Title")).toHaveValue("");
    expect(marker("Target")).not.toBeInTheDocument();
    expect(picker("Throw position")).toHaveAttribute("aria-pressed", "true");
  });

  it("shows what is wrong without calling the API, until the map is clicked", async () => {
    const svg = renderForm({ map: mirage });

    await submit();

    expect(await screen.findByText("Enter a title.")).toBeInTheDocument();
    expect(screen.getAllByText(/^Click the map, or/)).toHaveLength(2);
    expect(post).not.toHaveBeenCalled();

    clickMap(svg, 100, 200);
    await waitFor(() =>
      expect(screen.getAllByText(/^Click the map, or/)).toHaveLength(1),
    );
  });

  it("shows a bad altitude next to its position", async () => {
    renderForm({ map: mirage });

    await userEvent.type(field("Target", "Z (optional)"), "high");
    await submit();

    expect(
      await within(screen.getByRole("group", { name: "Target" })).findByText(
        /Enter the altitude/,
      ),
    ).toBeInTheDocument();
  });

  it("has no level to choose on a map with one", () => {
    renderForm({ map: mirage });
    expect(screen.queryByLabelText("Level")).not.toBeInTheDocument();
  });

  it("keeps the input and shows the message when the backend refuses", async () => {
    post.mockResolvedValue({
      error: { message: "invalid input: unknown map" },
      response: { ok: false },
    });
    const svg = renderForm({ map: mirage });
    clickMap(svg, 1, 2);
    clickMap(svg, 3, 4);
    await userEvent.type(screen.getByLabelText("Title"), "Window smoke");
    await userEvent.type(screen.getByLabelText("Pitch"), "0");
    await userEvent.type(screen.getByLabelText("Yaw"), "0");

    await submit();

    expect(await screen.findByText(/unknown map/)).toBeInTheDocument();
    expect(screen.getByLabelText("Title")).toHaveValue("Window smoke");
    expect(push).not.toHaveBeenCalled();
  });
});

describe("the positions", () => {
  it("can be typed in and show up on the map", async () => {
    const svg = renderForm({ map: mirage });

    await userEvent.type(field("Throw position", "X"), "50");
    expect(marker("Throw position")).not.toBeInTheDocument();
    await userEvent.type(field("Throw position", "Y"), "-60");

    expect(
      svg.querySelector('[data-marker="throw"] circle')!.getAttribute("cx"),
    ).toBe("50");
  });

  it("a click changes the chosen position and stays with it when both are set", async () => {
    const svg = renderForm({ map: nuke, lineup: stored });

    clickMap(svg, 110, 210);
    expect(field("Throw position", "X")).toHaveValue("110");
    expect(picker("Throw position")).toHaveAttribute("aria-pressed", "true");

    await userEvent.click(picker("Target"));
    clickMap(svg, 310, 410);
    expect(field("Target", "X")).toHaveValue("310");
    // the click was on the upper level, and the old altitude no longer applies
    expect(field("Target", "Level")).toHaveValue("default");
    expect(field("Target", "Z (optional)")).toHaveValue("");
  });

  it("a click on a marker chooses its position", async () => {
    renderForm({
      map: nuke,
      lineup: { ...stored, targetLayer: "default" },
    });

    fireEvent.click(marker("Target")!);

    expect(picker("Target")).toHaveAttribute("aria-pressed", "true");
  });

  it("a marker can be dragged", () => {
    const svg = renderForm({
      map: nuke,
      lineup: { ...stored, targetLayer: "default" },
    });

    fireEvent.pointerDown(marker("Target")!, {
      pointerId: 1,
      clientX: 300,
      clientY: 400,
    });
    fireEvent.pointerMove(svg, { pointerId: 1, clientX: 350, clientY: 420 });

    expect(field("Target", "X")).toHaveValue("350");
    expect(field("Target", "Y")).toHaveValue("-420");
    expect(field("Throw position", "X")).toHaveValue("100");
    expect(picker("Target")).toHaveAttribute("aria-pressed", "true");
  });
});

describe("a stored lineup", () => {
  it("is replaced with the changed values", async () => {
    put.mockResolvedValue({ data: stored, response: { ok: true } });
    renderForm({ map: nuke, lineup: stored });
    const title = screen.getByLabelText("Title");
    expect(title).toHaveValue("Vent smoke");

    await userEvent.clear(title);
    await userEvent.type(title, "Vent smoke v2");
    await userEvent.selectOptions(field("Throw position", "Level"), "Lower");
    await submit("Save changes");

    await waitFor(() => expect(push).toHaveBeenCalledWith("/lineups/7"));
    expect(put).toHaveBeenCalledWith("/lineups/{id}", {
      params: { path: { id: "7" } },
      body: expect.objectContaining({
        title: "Vent smoke v2",
        throwLayer: "lower",
        targetLayer: "lower",
        throw: { x: 100, y: -200, z: 10 },
        tags: ["b-site"],
      }),
    });
    expect(post).not.toHaveBeenCalled();
  });
});
