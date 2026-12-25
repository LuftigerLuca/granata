import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { DemoThrow } from "@/lib/demos/throws";

const post = vi.fn();
const push = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ push, refresh }) }));

import { DemoThrows } from "./demo-throws";

const map = {
  slug: "mirage",
  name: "Mirage",
  layers: [
    {
      id: "1",
      slug: "default",
      name: "Default",
      position: 1,
      radar: {
        imagePath: "/radar/mirage.png",
        width: 1024,
        height: 1024,
        originX: 0,
        originY: 0,
        scale: 1,
      },
    },
  ],
};

const demoThrow = (id: string, extra: Partial<DemoThrow>): DemoThrow => ({
  id,
  round: 1,
  player: "ropz",
  grenadeType: "smoke",
  side: "t",
  technique: "jump",
  strength: "left_click",
  throwLayer: "default",
  targetLayer: "default",
  throw: { x: 100, y: -100, z: 0 },
  target: { x: 500, y: -500, z: 0 },
  pitch: 0,
  yaw: 0,
  ...extra,
});
const throws = [
  demoThrow("a", {}),
  demoThrow("b", { player: "Magisk", grenadeType: "flash" }),
  demoThrow("c", { round: 2, grenadeType: "molotov" }),
];
const SMOKE = "Round 1, ropz: Smoke";
const FLASH = "Round 1, Magisk: Flash";
const MOLOTOV = "Round 2, ropz: Molotov";

beforeEach(() => vi.clearAllMocks());

const button = (name: string) => screen.getByRole("button", { name });
const checkbox = (name: string) => screen.getByRole("checkbox", { name });
const listed = () =>
  screen
    .queryAllByRole("checkbox")
    .map((box) => box.getAttribute("aria-label"));
const form = (name: string) => within(screen.getByRole("group", { name }));

describe("picking throws", () => {
  it("shows every throw in the list and on the map", () => {
    render(<DemoThrows map={map} throws={throws} />);

    expect(listed()).toEqual([SMOKE, FLASH, MOLOTOV]);
    expect(button(SMOKE)).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByRole("status")).toHaveTextContent("3 of 3 throws");
    expect(button("Continue with 0 picked")).toBeDisabled();
  });

  it("filters by grenade, player and round", async () => {
    const user = userEvent.setup();
    render(<DemoThrows map={map} throws={throws} />);

    await user.click(button("Smoke"));
    expect(listed()).toEqual([SMOKE]);
    expect(
      screen.queryByRole("button", { name: FLASH }),
    ).not.toBeInTheDocument();
    await user.click(button("Smoke"));

    const player = screen.getByLabelText("Player");
    expect(
      within(player)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual(["All players", "Magisk", "ropz"]);
    await user.selectOptions(player, "ropz");
    expect(listed()).toEqual([SMOKE, MOLOTOV]);

    await user.selectOptions(screen.getByLabelText("Round"), "Round 2");
    expect(listed()).toEqual([MOLOTOV]);

    await user.selectOptions(player, "Magisk");
    expect(screen.getByText("No throws match the filters.")).toBeVisible();
    await user.selectOptions(screen.getByLabelText("Round"), "All rounds");
    expect(listed()).toEqual([FLASH]);
  });

  it("picks in the list and on the map and shows the targets", async () => {
    const user = userEvent.setup();
    const { container } = render(<DemoThrows map={map} throws={throws} />);

    await user.click(checkbox(SMOKE));
    await user.click(button(MOLOTOV));

    expect(button(SMOKE)).toHaveAttribute("aria-pressed", "true");
    expect(checkbox(MOLOTOV)).toBeChecked();
    expect(container.querySelectorAll("[data-line]")).toHaveLength(2);
    // A click on a target picks nothing.
    await user.click(button(`Target of ${SMOKE}`));
    expect(button("Continue with 2 picked")).toBeEnabled();

    // A filter hides picked throws, but they stay picked.
    await user.click(button("Smoke"));
    expect(container.querySelectorAll("[data-line]")).toHaveLength(1);
    expect(button("Continue with 2 picked")).toBeEnabled();

    await user.click(checkbox(SMOKE));
    expect(button("Continue with 1 picked")).toBeEnabled();
    await user.click(button("Clear"));
    expect(button("Continue with 0 picked")).toBeDisabled();
  });

  it("takes at most 50 throws", async () => {
    const many = Array.from({ length: 51 }, (_, i) =>
      demoThrow(String(i), { round: i + 1 }),
    );
    render(<DemoThrows map={map} throws={many} />);

    for (const box of screen.getAllByRole("checkbox")) {
      box.click();
    }

    expect(await screen.findByRole("alert")).toHaveTextContent("at most 50");
    expect(button("Continue with 51 picked")).toBeDisabled();
  });

  it("says when the demo has no throws", () => {
    render(<DemoThrows map={map} throws={[]} />);

    expect(
      screen.getByText("No grenade throws were found in this demo."),
    ).toBeVisible();
  });
});

describe("creating the lineups", () => {
  async function review(...names: string[]) {
    const user = userEvent.setup();
    render(<DemoThrows map={map} throws={throws} />);
    for (const name of names) {
      await user.click(checkbox(name));
    }
    await user.click(button(`Continue with ${names.length} picked`));
    return user;
  }

  it("saves the changed fields and opens the map", async () => {
    post.mockResolvedValue({ data: [], response: { ok: true } });
    const user = await review(MOLOTOV, SMOKE);

    expect(form(SMOKE).getByLabelText("Title")).toHaveValue(
      "Smoke by ropz, round 1",
    );
    const title = form(MOLOTOV).getByLabelText("Title");
    await user.clear(title);
    await user.type(title, "Bench molotov");
    await user.selectOptions(
      form(MOLOTOV).getByLabelText("Technique"),
      "Standing",
    );
    await user.type(form(MOLOTOV).getByLabelText("Tags"), "a-site, retake");
    await user.click(button("Create 2 lineups"));

    expect(post).toHaveBeenCalledExactlyOnceWith("/lineups/batch", {
      body: [
        expect.objectContaining({
          map: "mirage",
          title: "Smoke by ropz, round 1",
          grenadeType: "smoke",
          technique: "jump",
          throw: { x: 100, y: -100, z: 0 },
        }),
        expect.objectContaining({
          title: "Bench molotov",
          grenadeType: "molotov",
          technique: "standing",
          tags: ["a-site", "retake"],
        }),
      ],
    });
    expect(push).toHaveBeenCalledWith("/maps/mirage");
    expect(refresh).toHaveBeenCalled();
    // The next visit starts with nothing picked.
    expect(button("Continue with 0 picked")).toBeDisabled();
  });

  it("keeps the changes when more throws are picked", async () => {
    const user = await review(SMOKE);
    expect(button("Create 1 lineup")).toBeEnabled();
    await user.type(form(SMOKE).getByLabelText("Title"), "!");

    await user.click(button("Back to the throws"));
    expect(checkbox(SMOKE)).toBeChecked();
    await user.click(checkbox(FLASH));
    await user.click(button("Continue with 2 picked"));

    expect(form(SMOKE).getByLabelText("Title")).toHaveValue(
      "Smoke by ropz, round 1!",
    );
    expect(form(FLASH).getByLabelText("Title")).toHaveValue(
      "Flash by Magisk, round 1",
    );
  });

  it("shows invalid fields and failures", async () => {
    post.mockResolvedValue({
      error: { code: "invalid_input", message: "lineup 1: too bad" },
      response: { ok: false, status: 400 },
    });
    const user = await review(SMOKE);
    const title = form(SMOKE).getByLabelText("Title");

    await user.clear(title);
    await user.click(button("Create 1 lineup"));
    expect(await screen.findByText("Enter a title.")).toBeVisible();
    expect(post).not.toHaveBeenCalled();

    await user.type(title, "Window");
    await user.click(button("Create 1 lineup"));
    expect(await screen.findByText(/too bad/)).toBeVisible();
    expect(push).not.toHaveBeenCalled();
    expect(title).toHaveValue("Window");
  });
});
