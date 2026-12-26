import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const del = vi.fn();
const post = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ DELETE: del, POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));

import { CopyStrat, DeleteStrat } from "./strat-actions";

const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));

beforeEach(() => vi.clearAllMocks());

it("deletes a strat only after a confirmation", async () => {
  del.mockResolvedValue({ response: { ok: true } });
  render(<DeleteStrat id="7" name="A execute" />);

  await click("Delete strat");
  expect(screen.getByRole("alertdialog")).toHaveTextContent("A execute");
  expect(del).not.toHaveBeenCalled();
  await click("Delete");

  expect(del).toHaveBeenCalledWith("/strats/{id}", {
    params: { path: { id: "7" } },
  });
  await waitFor(() => expect(router.push).toHaveBeenCalledWith("/strats"));
  expect(router.refresh).toHaveBeenCalled();
});

describe("CopyStrat", () => {
  it("leads to the copy", async () => {
    post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });
    render(<CopyStrat id="7" />);

    await click("Copy to my strats");

    expect(post).toHaveBeenCalledWith("/strats/{id}/copy", {
      params: { path: { id: "7" } },
    });
    expect(router.push).toHaveBeenCalledWith("/strats/9");
    expect(router.refresh).toHaveBeenCalled();
  });

  it("says why it failed", async () => {
    post.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(<CopyStrat id="7" />);

    await click("Copy to my strats");

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.push).not.toHaveBeenCalled();
  });
});
