import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";

const post = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { QuizRound, type QuizQuestion } from "./quiz-round";

// One game unit is one pixel, and y points down with -y.
const layer = (slug: string, name: string) => ({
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
const question = (id: string, title: string): QuizQuestion => ({
  map: {
    name: "Nuke",
    layers: [layer("default", "Upper"), layer("lower", "Lower")],
  },
  lineup: {
    id,
    title,
    map: "nuke",
    throwLayer: "default",
    targetLayer: "default",
    grenadeType: "smoke",
    side: "ct",
    throw: { x: 100, y: -200 },
    target: { x: 300, y: -400 },
  } as Lineup,
});
const vent = question("1", "Vent smoke");
const heaven = question("2", "Heaven smoke");

/** Clicks the map at a pixel of the radar image. */
function tap(x: number, y: number) {
  const svg = screen.getByRole("application", { name: "Nuke radar" });
  svg.getBoundingClientRect = () =>
    ({ left: 0, top: 0, width: 1024, height: 1024 }) as DOMRect;
  fireEvent.click(svg, { clientX: x, clientY: y });
}
const button = (name: string) => screen.getByRole("button", { name });
const click = (name: string) => userEvent.click(button(name));
async function answer(x: number, y: number) {
  tap(x, y);
  await click("Check");
  await click("Next");
}
const ok = { data: {}, response: { ok: true } };
const failure = {
  error: { message: "no luck" },
  response: { ok: false },
};

beforeEach(() => {
  vi.resetAllMocks();
  post.mockResolvedValue(ok);
});

describe("QuizRound", () => {
  it("shows the target and takes the last guess before the check", async () => {
    render(<QuizRound questions={[vent]} />);

    expect(screen.getByText("Question 1 of 1")).toBeInTheDocument();
    expect(screen.getByText(/^Nuke · Smoke/)).toHaveTextContent(
      "Nuke · Smoke · CT",
    );
    expect(button("Target")).toBeInTheDocument();
    expect(screen.queryByLabelText("Throw position")).not.toBeInTheDocument();
    expect(button("Check")).toBeDisabled();

    tap(900, 900);
    tap(100, 500);
    expect(button("Your guess")).toBeInTheDocument();
    await click("Check");

    expect(screen.getByText("Close, 8 m away")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Vent smoke" })).toHaveFocus();
    expect(button("Throw position")).toBeInTheDocument();
    const line = document.querySelector("[data-line=deviation]");
    expect(line).toHaveAttribute("y1", "500");
    expect(line).toHaveAttribute("y2", "200");

    // The answer is final.
    tap(100, 200);
    expect(screen.getByText("Close, 8 m away")).toBeInTheDocument();
  });

  it("does not accept the right place on the wrong level", async () => {
    render(<QuizRound questions={[vent]} />);

    await userEvent.click(screen.getByRole("tab", { name: "Lower" }));
    tap(100, 200);
    await click("Check");

    expect(
      screen.getByText("Missed, that is the wrong level"),
    ).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Upper" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
  });

  it("sums the round up and stores nothing on its own", async () => {
    render(<QuizRound questions={[vent, heaven]} />);

    await answer(100, 200);
    expect(screen.getByText("Question 2 of 2")).toBeInTheDocument();
    expect(button("Check")).toBeDisabled();
    await answer(1000, 1000);

    expect(
      screen.getByRole("heading", { name: "Round complete" }),
    ).toHaveFocus();
    const count = (rating: string) =>
      screen.getByText(rating, { selector: "dt" }).nextElementSibling;
    expect(count("Spot on")).toHaveTextContent("1");
    expect(count("Close")).toHaveTextContent("0");
    expect(count("Missed")).toHaveTextContent("1");
    const [first, second] = screen.getAllByRole("listitem");
    expect(first).toHaveTextContent("Vent smokeSpot on, 0 m away");
    expect(second).toHaveTextContent("Heaven smokeMissed, 31 m away");
    expect(screen.getByRole("link", { name: "Vent smoke" })).toHaveAttribute(
      "href",
      "/lineups/1",
    );
    expect(post).not.toHaveBeenCalled();
  });

  it("counts the round as reviews on request, and tries only the rest again", async () => {
    render(<QuizRound questions={[vent, heaven]} />);
    await answer(100, 200);
    await answer(1000, 1000);

    post.mockResolvedValueOnce(failure);
    await click("Count as reviews");
    const sent = (id: string, grade: string) => [
      "/lineups/{id}/reviews",
      { params: { path: { id } }, body: { grade } },
    ];
    expect(post.mock.calls).toEqual([sent("1", "good"), sent("2", "again")]);
    expect(screen.getByRole("alert")).toHaveTextContent("Vent smoke: no luck");

    post.mockClear();
    await click("Count as reviews");
    expect(post.mock.calls).toEqual([sent("1", "good")]);
    expect(screen.getByRole("status")).toHaveTextContent(
      "The round counts for your learning status.",
    );
    expect(
      screen.queryByRole("button", { name: "Count as reviews" }),
    ).not.toBeInTheDocument();
  });

  it("starts a new round", async () => {
    render(<QuizRound questions={[vent]} />);
    await answer(100, 200);

    await click("New round");

    expect(refresh).toHaveBeenCalledOnce();
    expect(screen.getByText("Question 1 of 1")).toBeInTheDocument();
  });
});
