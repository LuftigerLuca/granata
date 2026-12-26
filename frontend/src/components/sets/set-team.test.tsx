import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LineupSet } from "@/lib/sets/schema";
import type { Team } from "@/lib/teams/schema";

const api = { PUT: vi.fn(), DELETE: vi.fn() };
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({ createApiClient: () => api }));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { SetTeam } from "./set-team";

const set = { id: "7", name: "A execute" } as LineupSet;
const teams = [
  { id: "1", name: "Five Stack", role: "owner" },
  { id: "2", name: "Aim Club", role: "editor" },
  { id: "3", name: "Readers", role: "viewer" },
] as Team[];
const params = { path: { id: "7" } };

beforeEach(() => {
  vi.clearAllMocks();
  api.PUT.mockResolvedValue({ response: { ok: true } });
  api.DELETE.mockResolvedValue({ response: { ok: true } });
});

describe("the team of a private set", () => {
  it("can be one that the owner can edit", async () => {
    render(<SetTeam set={set} teams={teams} />);
    expect(
      screen.getAllByRole("option").map((option) => option.textContent),
    ).toEqual(["Choose a team", "Five Stack", "Aim Club"]);
    const share = screen.getByRole("button", { name: "Share" });
    expect(share).toBeDisabled();

    await userEvent.selectOptions(
      screen.getByLabelText("Share with a team"),
      "Aim Club",
    );
    await userEvent.click(share);

    expect(api.PUT).toHaveBeenCalledWith("/sets/{id}/team", {
      params,
      body: { teamId: "2" },
    });
    expect(refresh).toHaveBeenCalledOnce();
  });

  it("stays empty when sharing fails", async () => {
    api.PUT.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(<SetTeam set={set} teams={teams} />);
    await userEvent.selectOptions(screen.getByRole("combobox"), "Five Stack");
    await userEvent.click(screen.getByRole("button", { name: "Share" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(refresh).not.toHaveBeenCalled();
  });

  it("needs a team", () => {
    render(<SetTeam set={set} teams={[teams[2]]} />);

    expect(screen.getByText(/You are in no team/)).toBeInTheDocument();
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });
});

describe("a set of a team", () => {
  it("can be taken back after a confirmation", async () => {
    const team = { id: "1", name: "Five Stack" };
    render(<SetTeam set={{ ...set, team }} teams={teams} />);
    expect(screen.getByText(/“Five Stack” can see this set/)).toBeVisible();

    await userEvent.click(screen.getByRole("button", { name: "Take back" }));
    expect(api.DELETE).not.toHaveBeenCalled();
    await userEvent.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", {
        name: "Take back",
      }),
    );

    expect(api.DELETE).toHaveBeenCalledWith("/sets/{id}/team", { params });
    await waitFor(() => expect(refresh).toHaveBeenCalledOnce());
  });
});
