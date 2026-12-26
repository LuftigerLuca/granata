import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";

const put = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ PUT: put }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { LineupFavorite } from "./lineup-favorite";

const ui = (favorite?: boolean) => (
  <LineupFavorite lineup={{ id: "7", title: "Window", favorite } as Lineup} />
);
const star = () => screen.getByRole("button", { name: "Favorite Window" });
const sent = (favorite: boolean) => [
  "/lineups/{id}/favorite",
  { params: { path: { id: "7" } }, body: { favorite } },
];

beforeEach(() => {
  vi.clearAllMocks();
  put.mockResolvedValue({ response: { ok: true } });
});

describe("LineupFavorite", () => {
  it("marks a lineup and takes the mark away", async () => {
    render(ui(false));
    expect(star()).toHaveAttribute("aria-pressed", "false");

    await userEvent.click(star());
    expect(star()).toHaveAttribute("aria-pressed", "true");
    expect(put).toHaveBeenLastCalledWith(...sent(true));

    await userEvent.click(star());
    expect(star()).toHaveAttribute("aria-pressed", "false");
    expect(put).toHaveBeenLastCalledWith(...sent(false));
    await waitFor(() => expect(refresh).toHaveBeenCalledTimes(2));
  });

  it("follows a change made elsewhere on the page", () => {
    const { rerender } = render(ui(false));

    rerender(ui(true));

    expect(star()).toHaveAttribute("aria-pressed", "true");
  });

  it("goes back and says why when a change failed", async () => {
    put.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(ui(true));

    await userEvent.click(star());

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(star()).toHaveAttribute("aria-pressed", "true");
    expect(refresh).not.toHaveBeenCalled();
  });

  it("is empty for a lineup shared by link", () => {
    const { container } = render(ui());

    expect(container).toBeEmptyDOMElement();
  });
});
