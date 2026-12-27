import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import type { DemoRoundDetails } from "@/lib/demos/round-strat";
import type { StratPlan } from "@/lib/strats/schema";

const post = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));
vi.mock("@/components/strats/strat-map", () => ({
  StratMap: ({
    phase,
    highlighted,
    onSelect,
  }: {
    phase: number;
    highlighted?: number;
    onSelect: (slot: number) => void;
  }) => (
    <button onClick={() => onSelect(1)}>
      map of {phase}, highlights {highlighted ?? "nobody"}
    </button>
  ),
}));

import { RoundStratForm } from "./round-strat-form";

const map = { slug: "nuke", name: "Nuke", layers: [] };
const here = { x: 0, y: 0, layer: "default" };
const details: DemoRoundDetails = {
  round: { number: 3, duration: 60.5, planted: 31.2 },
  plantedAt: here,
  players: [
    {
      id: 7,
      name: "s1mple",
      side: "t",
      carried: [],
      path: [{ time: 0, at: here, yaw: 0 }],
    },
  ],
  throws: [],
};
const phases = () =>
  within(screen.getByRole("list", { name: "Phases" }))
    .getAllByRole("button")
    .map((b) => b.textContent);
const end = (phase: number) =>
  screen.getByLabelText(`End of phase ${phase} in seconds`);
const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));

beforeEach(() => vi.clearAllMocks());

it("creates the strat that the preview shows and opens its editor", async () => {
  post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });
  render(<RoundStratForm map={map} details={details} side="t" />);

  expect(phases()).toEqual([
    "1. 0:00–0:20",
    "2. 0:20–0:32",
    "3. 0:32–0:40",
    "4. 0:40–1:00",
  ]);
  expect(screen.getByText("Player 1: s1mple")).toBeInTheDocument();
  expect(
    screen.getByText(/lasts 1:00 and the bomb is planted after 0:31\./),
  ).toBeInTheDocument();
  expect(
    screen.queryByRole("region", { name: "Left out" }),
  ).not.toBeInTheDocument();
  await userEvent.clear(screen.getByLabelText("Name"));
  await userEvent.type(screen.getByLabelText("Name"), "Ramp");
  await click("Create strat");

  expect(post).toHaveBeenCalledWith("/strats", {
    body: {
      map: "nuke",
      side: "t",
      name: "Ramp",
      description: "",
      plan: expect.anything(),
    },
  });
  const { plan }: { plan: StratPlan } = post.mock.calls[0][1].body;
  expect(plan.phases).toHaveLength(4);
  expect(JSON.stringify(plan)).not.toContain("s1mple");
  expect(router.push).toHaveBeenCalledWith("/strats/9/edit");
  expect(router.refresh).toHaveBeenCalled();
});

it("shows the chosen phase and highlights a player", async () => {
  render(<RoundStratForm map={map} details={details} side="t" />);

  await click("3. 0:32–0:40");
  await click("map of 2, highlights nobody");
  await click("map of 2, highlights 1");
  expect(
    screen.getByRole("button", { name: "map of 2, highlights nobody" }),
  ).toBeInTheDocument();
});

it("changes, joins and divides the phases", async () => {
  render(<RoundStratForm map={map} details={details} side="t" />);

  await userEvent.clear(end(1));
  // The preview waits for a time that makes sense.
  expect(screen.getByRole("alert")).toHaveTextContent("Every phase has to end");
  expect(phases()[0]).toBe("1. 0:00–0:20");
  expect(screen.getByRole("button", { name: "Create strat" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Divide phase 1" })).toBeDisabled();
  await userEvent.type(end(1), "15");
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  expect(phases()[0]).toBe("1. 0:00–0:15");

  await click("4. 0:40–1:00");
  await click("Join phase 3 with the next one");
  expect(phases()).toEqual(["1. 0:00–0:15", "2. 0:15–0:32", "3. 0:32–1:00"]);
  // The last phase was joined, so the one that is left is shown.
  await click("Divide phase 3");
  expect(phases().slice(2)).toEqual(["3. 0:32–0:46", "4. 0:46–1:00"]);
  await click("1. 0:00–0:15");
  await click("Divide phase 1");
  expect(phases()[0]).toBe("1. 0:00–0:07");
});

it("does not divide a phase of a second or a strat with twenty phases", async () => {
  render(
    <RoundStratForm
      map={map}
      details={{ ...details, round: { number: 1, duration: 22 } }}
      side="t"
    />,
  );
  expect(screen.getByText(/The round lasts 0:22\./)).toBeInTheDocument();
  const divide = () =>
    screen.getByRole("button", { name: /^Divide phase/ }) as HTMLButtonElement;
  // 22, 11, 5, 2 and 1 seconds
  for (let i = 0; i < 4; i++) {
    await userEvent.click(divide());
  }
  expect(divide()).toBeDisabled();
  while (phases().length < 20) {
    const longest = screen
      .getAllByRole("button", { name: /^\d+\. / })
      .findIndex((_, i, all) => {
        const [from, to] = all[i]
          .textContent!.split(". ")[1]
          .split("–")
          .map((t) => Number(t.split(":")[1]));
        return to - from > 1;
      });
    await userEvent.click(
      screen.getAllByRole("button", { name: /^\d+\. / })[longest],
    );
    await userEvent.click(divide());
  }
  await userEvent.click(
    screen.getAllByRole("button", { name: /^\d+\. / }).at(-1)!,
  );
  expect(divide()).toBeDisabled();
});

it("names what does not fit and why the strat was refused", async () => {
  post.mockResolvedValue({
    error: { message: "no luck" },
    response: { ok: false },
  });
  const [one] = details.players;
  render(
    <RoundStratForm
      map={map}
      details={{
        ...details,
        players: [1, 2, 3, 4, 5, 6].map((id) => ({
          ...one,
          id,
          name: `p${id}`,
        })),
      }}
      side="t"
    />,
  );
  expect(
    within(screen.getByRole("region", { name: "Left out" })).getByRole(
      "listitem",
    ),
  ).toHaveTextContent("p6 is left out");

  await click("Create strat");
  expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
  expect(router.push).not.toHaveBeenCalled();

  await userEvent.clear(screen.getByLabelText("Name"));
  await click("Create strat");
  expect(await screen.findByText("Enter a name.")).toBeInTheDocument();
  expect(post).toHaveBeenCalledTimes(1);
});
