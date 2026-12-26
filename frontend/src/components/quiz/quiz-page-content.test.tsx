import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

const getLineups = vi.fn();
vi.mock("@/lib/lineups/queries", () => ({ getLineups: () => getLineups() }));
vi.mock("@/lib/maps", () => ({
  getMaps: async () => [
    { slug: "mirage", layers: [{ radar: {} }] },
    { slug: "blind", layers: [{}] },
  ],
}));
vi.mock("./quiz-round", () => ({
  QuizRound: ({
    questions,
  }: {
    questions: { lineup: { id: string }; map: { slug: string } }[];
  }) => (
    <ul>
      {questions.map(({ lineup, map }) => (
        <li key={lineup.id}>{map.slug}</li>
      ))}
    </ul>
  ),
}));

import { QuizContent } from "./quiz-page-content";

describe("QuizContent", () => {
  it("asks for ten lineups on maps with a radar", async () => {
    getLineups.mockResolvedValue([
      { id: "a", map: "blind" },
      { id: "b", map: "retired" },
      ...Array.from({ length: 12 }, (_, i) => ({ id: `${i}`, map: "mirage" })),
    ]);

    render(await QuizContent());

    expect(screen.getAllByText("mirage")).toHaveLength(10);
    expect(screen.getAllByRole("listitem")).toHaveLength(10);
  });

  it("leaves out lineups of others that the visitor does not learn", async () => {
    const lineup = (id: string, status: string, owner?: string) => ({
      id,
      map: "mirage",
      owner,
      progress: { status },
    });
    getLineups.mockResolvedValue([
      lineup("own", "new"),
      lineup("started", "learning", "bobby"),
      lineup("other", "new", "bobby"),
    ]);

    render(await QuizContent());

    expect(screen.getAllByRole("listitem")).toHaveLength(2);
  });

  it("says so when there is nothing to ask", async () => {
    getLineups.mockResolvedValue([]);

    render(await QuizContent());

    expect(screen.getByText("There is nothing to ask yet.")).toBeVisible();
    expect(
      screen.getByRole("link", { name: "Browse the maps" }),
    ).toHaveAttribute("href", "/maps");
  });
});
