import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";

const patch = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ PATCH: patch }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { LineupProgress } from "./lineup-progress";

const lineup = (progress?: Lineup["progress"]) =>
  ({ id: "7", title: "Window", progress }) as Lineup;
const status = () =>
  screen.getByRole("combobox", { name: "Learning status of Window" });
const favorite = () => screen.getByRole("button", { name: "Favorite Window" });
const sent = (body: object) => [
  "/lineups/{id}/progress",
  { params: { path: { id: "7" } }, body },
];

beforeEach(() => {
  vi.clearAllMocks();
  patch.mockResolvedValue({ response: { ok: true } });
});

describe("LineupProgress", () => {
  it("shows the status and the favorite", () => {
    render(
      <LineupProgress
        lineup={lineup({ status: "learning", favorite: true })}
      />,
    );

    expect(status()).toHaveDisplayValue("Learning");
    expect(favorite()).toHaveAttribute("aria-pressed", "true");
  });

  it("changes each of them on its own", async () => {
    render(
      <LineupProgress lineup={lineup({ status: "new", favorite: false })} />,
    );

    await userEvent.selectOptions(status(), "Known");
    expect(status()).toHaveDisplayValue("Known");
    expect(patch).toHaveBeenLastCalledWith(...sent({ status: "known" }));

    await userEvent.click(favorite());
    expect(favorite()).toHaveAttribute("aria-pressed", "true");
    expect(status()).toHaveDisplayValue("Known");
    expect(patch).toHaveBeenLastCalledWith(...sent({ favorite: true }));
    await waitFor(() => expect(refresh).toHaveBeenCalledTimes(2));
  });

  it("follows a change made elsewhere on the page", () => {
    const { rerender } = render(
      <LineupProgress lineup={lineup({ status: "new", favorite: false })} />,
    );

    rerender(
      <LineupProgress lineup={lineup({ status: "known", favorite: false })} />,
    );
    expect(status()).toHaveDisplayValue("Known");
    rerender(
      <LineupProgress lineup={lineup({ status: "known", favorite: true })} />,
    );
    expect(favorite()).toHaveAttribute("aria-pressed", "true");
  });

  it("goes back and says why when a change failed", async () => {
    patch.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(
      <LineupProgress lineup={lineup({ status: "new", favorite: false })} />,
    );

    await userEvent.selectOptions(status(), "Known");

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(status()).toHaveDisplayValue("New");
    expect(refresh).not.toHaveBeenCalled();
  });

  it("is empty for a lineup of somebody else", () => {
    const { container } = render(<LineupProgress lineup={lineup()} />);

    expect(container).toBeEmptyDOMElement();
  });
});
