import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const del = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ DELETE: del }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));

import { DeleteSet } from "./delete-set";

const set = {
  id: "7",
  map: "mirage",
  name: "A execute",
  description: "",
  lineupCount: 0,
  editable: true,
  createdAt: "",
  updatedAt: "",
};
const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));

beforeEach(() => vi.clearAllMocks());

describe("DeleteSet", () => {
  it("deletes the set only after a confirmation", async () => {
    del.mockResolvedValue({ response: { ok: true } });
    render(<DeleteSet set={set} />);

    await click("Delete set");
    expect(screen.getByRole("alertdialog")).toHaveTextContent("A execute");
    expect(del).not.toHaveBeenCalled();
    await click("Delete");

    expect(del).toHaveBeenCalledWith("/sets/{id}", {
      params: { path: { id: "7" } },
    });
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/sets"));
    expect(router.refresh).toHaveBeenCalled();
  });

  it("keeps the set when the visitor cancels", async () => {
    render(<DeleteSet set={set} />);

    await click("Delete set");
    await click("Cancel");

    await waitFor(() =>
      expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument(),
    );
    expect(del).not.toHaveBeenCalled();
  });

  it("stays open and says why it failed", async () => {
    del.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(<DeleteSet set={set} />);

    await click("Delete set");
    await click("Delete");

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.push).not.toHaveBeenCalled();
  });
});
