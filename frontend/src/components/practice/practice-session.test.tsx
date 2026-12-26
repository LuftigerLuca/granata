import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";

const post = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { PracticeSession, type PracticeCard } from "./practice-session";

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
const map = {
  name: "Nuke",
  layers: [layer("default", "Upper"), layer("lower", "Lower")],
};
const card = (id: string, title: string): PracticeCard => ({
  map,
  lineup: {
    id,
    title,
    map: "nuke",
    throwLayer: "default",
    targetLayer: "lower",
    description: "Aim at the pipe.",
    grenadeType: "smoke",
    side: "ct",
    technique: "run_jump",
    strength: "left_click",
    throw: { x: 100, y: -200 },
    target: { x: 300, y: -400 },
    pitch: -12.5,
    yaw: 90,
    tags: ["secret"],
    media: [{ id: "a" }],
    createdAt: "2026-12-25T00:00:00Z",
    updatedAt: "2026-12-25T00:00:00Z",
  } as Lineup,
});
const vent = card("1", "Vent smoke");
const heaven = card("2", "Heaven smoke");

const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));
const heading = (name: string) => screen.getByRole("heading", { name });
async function answer(grade: string) {
  await click("Show solution");
  await click(grade);
}

beforeEach(() => {
  vi.clearAllMocks();
  post.mockResolvedValue({
    data: { status: "learning", favorite: false, dueOn: "2027-01-01" },
    response: { ok: true },
  });
});

describe("PracticeSession", () => {
  it("shows only the target until the solution is asked for", async () => {
    render(<PracticeSession cards={[vent]} hasMore={false} />);

    expect(screen.getByText("Lineup 1 of 1")).toBeInTheDocument();
    expect(heading("Vent smoke")).toHaveFocus();
    expect(screen.getByText(/^Nuke · Smoke/)).toHaveTextContent(
      "Nuke · Smoke · CT",
    );
    expect(screen.getByRole("tab", { name: "Lower" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByLabelText("Target")).toBeInTheDocument();
    expect(screen.queryByLabelText("Throw position")).not.toBeInTheDocument();
    expect(screen.queryByText("Running jump throw")).not.toBeInTheDocument();
    expect(screen.queryByText("Aim at the pipe.")).not.toBeInTheDocument();
    expect(screen.queryByText("secret")).not.toBeInTheDocument();
    expect(screen.queryByRole("img", { name: /Screenshot/ })).toBeNull();
    expect(screen.queryByRole("group")).not.toBeInTheDocument();

    await click("Show solution");

    expect(heading("Vent smoke")).toHaveFocus();
    expect(screen.getByLabelText("Throw position")).toBeInTheDocument();
    expect(screen.getByText("Running jump throw")).toBeInTheDocument();
    expect(screen.getByText("-12.5°")).toBeInTheDocument();
    expect(screen.getByRole("img", { name: /Screenshot 1/ })).toBeVisible();
    expect(
      screen.queryByRole("button", { name: "Show solution" }),
    ).not.toBeInTheDocument();
  });

  it("stores the grades and sums the session up", async () => {
    render(<PracticeSession cards={[vent, heaven]} hasMore={false} />);

    await answer("Again");
    expect(post).toHaveBeenLastCalledWith("/lineups/{id}/reviews", {
      params: { path: { id: "1" } },
      body: { grade: "again" },
    });
    expect(screen.getByText("Lineup 2 of 2")).toBeInTheDocument();
    expect(heading("Heaven smoke")).toHaveFocus();
    expect(
      screen.getByRole("button", { name: "Show solution" }),
    ).toBeInTheDocument();

    await answer("Easy");
    expect(heading("Session complete")).toHaveFocus();
    expect(screen.getByText("You reviewed 2 lineups.")).toBeInTheDocument();
    const count = (grade: string) =>
      screen.getByText(grade, { selector: "dt" }).nextElementSibling;
    expect(count("Again")).toHaveTextContent("1");
    expect(count("Hard")).toHaveTextContent("0");
    expect(count("Good")).toHaveTextContent("0");
    expect(count("Easy")).toHaveTextContent("1");
    const [first, second] = screen.getAllByRole("listitem");
    expect(first).toHaveTextContent("Vent smokeAgainNext on Jan 1, 2027");
    expect(second).toHaveTextContent("Heaven smokeEasyNext on Jan 1, 2027");
    expect(within(first).getByRole("link")).toHaveAttribute(
      "href",
      "/lineups/1",
    );
    expect(
      screen.queryByRole("button", { name: "Practice more" }),
    ).not.toBeInTheDocument();
  });

  it("does not take a second grade while the first is being stored", async () => {
    post.mockReturnValue(new Promise(() => {}));
    render(<PracticeSession cards={[vent]} hasMore={false} />);

    await answer("Good");

    for (const button of within(screen.getByRole("group")).getAllByRole(
      "button",
    )) {
      expect(button).toBeDisabled();
    }
  });

  it("stays on the card when storing fails, to try again", async () => {
    post.mockResolvedValueOnce({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(<PracticeSession cards={[vent]} hasMore={false} />);

    await answer("Good");
    expect(screen.getByRole("alert")).toHaveTextContent("no luck");

    await click("Good");
    expect(screen.getByText("You reviewed 1 lineup.")).toBeInTheDocument();
  });

  it("lets the visitor skip a lineup that cannot be stored", async () => {
    post.mockResolvedValue({
      error: { message: "There is no such lineup." },
      response: { ok: false },
    });
    render(<PracticeSession cards={[vent]} hasMore={false} />);

    await answer("Good");
    await click("Skip this lineup");

    expect(screen.getByText("You reviewed 0 lineups.")).toBeInTheDocument();
    expect(screen.getByRole("listitem")).toHaveTextContent("Vent smokeSkipped");
  });

  it("goes on with the next lineups when more are due", async () => {
    render(<PracticeSession cards={[vent]} hasMore />);
    await answer("Hard");

    await click("Practice more");

    expect(refresh).toHaveBeenCalledOnce();
    expect(screen.getByText("Lineup 1 of 1")).toBeInTheDocument();
  });
});
