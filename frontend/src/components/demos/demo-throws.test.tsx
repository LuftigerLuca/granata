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

const landing = (name: string) => `Landing position of ${name}`;
const origin = (name: string) => `Throw position of ${name}`;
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
    for (const name of [SMOKE, FLASH, MOLOTOV]) {
      expect(button(landing(name))).toHaveAttribute("aria-pressed", "false");
      expect(button(origin(name))).toHaveAttribute("aria-pressed", "false");
    }
    expect(screen.getByRole("status")).toHaveTextContent("3 of 3 throws");
    expect(button("Continue with 0 picked")).toBeDisabled();
  });

  it("filters by grenade, player and round", async () => {
    const user = userEvent.setup();
    render(<DemoThrows map={map} throws={throws} />);

    await user.click(button("Smoke"));
    expect(listed()).toEqual([SMOKE]);
    expect(
      screen.queryByRole("button", { name: landing(FLASH) }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: origin(FLASH) }),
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

  it("shows the grenade where it lands and a dot where it is thrown from", () => {
    render(<DemoThrows map={map} throws={throws} />);

    const picture = button(landing(FLASH)).querySelector("[data-grenade]");
    expect(picture).toHaveAttribute("data-grenade", "flash");
    const dot = button(origin(FLASH));
    expect(dot.querySelector("[data-grenade]")).toBeNull();
    expect(dot.querySelector("circle")).toHaveAttribute("cx", "100");

    const legend = within(screen.getByRole("list", { name: "Legend" }));
    const [from, to] = legend.getAllByRole("listitem");
    expect(from).toHaveTextContent("Thrown from here");
    expect(from.querySelector("[data-grenade]")).toBeNull();
    expect(to).toHaveTextContent("Lands here");
    expect(to.querySelectorAll("[data-grenade]")).toHaveLength(4);
  });

  it("picks in the list and on both markers of a throw", async () => {
    const user = userEvent.setup();
    const { container } = render(<DemoThrows map={map} throws={throws} />);
    expect(container.querySelectorAll("[data-line]")).toHaveLength(0);
    expect(button(origin(SMOKE))).toHaveClass("opacity-65");

    await user.click(checkbox(SMOKE));
    await user.click(button(landing(MOLOTOV)));

    for (const name of [SMOKE, MOLOTOV]) {
      expect(checkbox(name)).toBeChecked();
      for (const end of [button(landing(name)), button(origin(name))]) {
        expect(end).toHaveAttribute("aria-pressed", "true");
        expect(end).not.toHaveClass("opacity-65");
      }
    }
    expect(container.querySelectorAll("[data-line]")).toHaveLength(2);

    await user.click(button(origin(MOLOTOV)));
    expect(checkbox(MOLOTOV)).not.toBeChecked();
    button(origin(MOLOTOV)).focus();
    await user.keyboard("{Enter}");
    expect(checkbox(MOLOTOV)).toBeChecked();
    expect(button(origin(MOLOTOV))).toHaveFocus();

    // A filter hides picked throws, but they stay picked.
    await user.click(button("Smoke"));
    expect(container.querySelectorAll("[data-line]")).toHaveLength(1);
    expect(button("Continue with 2 picked")).toBeEnabled();

    await user.click(checkbox(SMOKE));
    expect(button("Continue with 1 picked")).toBeEnabled();
    await user.click(button("Clear"));
    expect(button("Continue with 0 picked")).toBeDisabled();
  });

  it("puts the markers on their levels and says when a throw changes it", async () => {
    const user = userEvent.setup();
    const [upper] = map.layers;
    const lower = { ...upper, id: "2", slug: "lower", name: "Lower" };
    render(
      <DemoThrows
        map={{ ...map, layers: [upper, lower] }}
        throws={[throws[0], demoThrow("d", { round: 3, targetLayer: "lower" })]}
      />,
    );
    const VENT = "Round 3, ropz: Smoke";
    const from = `${origin(VENT)} on Default`;
    const to = `${landing(VENT)} on Lower`;

    expect(button(from)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: to })).toBeNull();
    const items = within(
      screen.getByRole("region", { name: "Throws" }),
    ).getAllByRole("listitem");
    expect(items[0]).not.toHaveTextContent("lands on");
    expect(items[1]).toHaveTextContent("lands on Lower");

    // A picked throw shows its other end, too, but faintly.
    await user.click(button(from));
    expect(button(to)).toHaveClass("opacity-50");

    await user.click(screen.getByRole("tab", { name: "Lower" }));
    expect(button(to)).not.toHaveClass("opacity-50");
    expect(button(from)).toHaveClass("opacity-50");
    expect(screen.queryByRole("button", { name: origin(SMOKE) })).toBeNull();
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

describe("known lineups", () => {
  const match = {
    lineupId: "l1",
    title: "Window smoke",
    hit: true,
    distance: 12.4,
    otherLevel: false,
  };
  const known = [
    demoThrow("a", { match }),
    demoThrow("b", {
      player: "Magisk",
      grenadeType: "flash",
      match: { ...match, title: "Mid flash", hit: false, distance: 320.6 },
    }),
    demoThrow("c", {
      round: 2,
      grenadeType: "molotov",
      match: { ...match, hit: false, distance: 40, otherLevel: true },
    }),
    demoThrow("d", { round: 3 }),
  ];
  const VENT = "Round 3, ropz: Smoke";
  const item = (name: string) =>
    within(checkbox(name).closest("li") as HTMLElement);

  it("sums up and says for each throw what is known", () => {
    render(<DemoThrows map={map} throws={known} />);

    expect(
      screen.getByText("3 of 4 throws are known lineups, 2 of them missed."),
    ).toBeVisible();
    expect(item(SMOKE).getByText(/^Known, on target/)).not.toHaveTextContent(
      "landed",
    );
    expect(
      item(SMOKE).getByRole("link", { name: "Window smoke" }),
    ).toHaveAttribute("href", "/lineups/l1");
    expect(item(FLASH).getByText(/^Known, missed/)).toHaveTextContent(
      "Known, missed: Mid flash · landed 321 units from the target",
    );
    expect(item(MOLOTOV).getByText(/^Known, missed/)).toHaveTextContent(
      "landed on another level, 40 units from the target",
    );
    expect(item(VENT).getByText("Not in the library")).toBeVisible();
    expect(item(VENT).queryByRole("link")).toBeNull();
  });

  it("says that throws of moving players are less reliable", () => {
    const { rerender } = render(<DemoThrows map={map} throws={known} />);
    expect(screen.queryByText(/less reliably/)).toBeNull();
    rerender(
      <DemoThrows
        map={map}
        throws={[...known, demoThrow("e", { round: 4, technique: "run" })]}
      />,
    );
    expect(screen.getByText(/less reliably/)).toBeVisible();
  });

  it("filters by status together with the others", async () => {
    const user = userEvent.setup();
    render(<DemoThrows map={map} throws={known} />);

    await user.click(button("Known, missed"));
    expect(listed()).toEqual([FLASH, MOLOTOV]);
    await user.selectOptions(screen.getByLabelText("Round"), "Round 2");
    expect(listed()).toEqual([MOLOTOV]);
    await user.selectOptions(screen.getByLabelText("Round"), "All rounds");
    await user.click(button("Known, missed"));
    await user.click(button("Not in the library"));
    expect(listed()).toEqual([VENT]);
    // The summary is about the whole demo.
    expect(screen.getByText(/^3 of 4 throws are known/)).toBeVisible();
  });

  it("warns about a known lineup and still creates it", async () => {
    post.mockResolvedValue({ data: [], response: { ok: true } });
    const user = userEvent.setup();
    render(<DemoThrows map={map} throws={known} />);
    await user.click(checkbox(SMOKE));
    await user.click(checkbox(VENT));
    await user.click(button("Continue with 2 picked"));

    const note = form(SMOKE).getByRole("note");
    expect(note).toHaveTextContent("probably in the library");
    const link = within(note).getByRole("link", { name: /^Window smoke/ });
    expect(link).toHaveAttribute("href", "/lineups/l1");
    expect(link).toHaveAttribute("target", "_blank");
    expect(form(VENT).queryByRole("note")).toBeNull();

    await user.click(button("Create 2 lineups"));
    expect(post).toHaveBeenCalledOnce();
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
