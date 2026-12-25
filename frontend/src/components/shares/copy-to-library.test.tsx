import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));

import { CopyToLibrary } from "./copy-to-library";

const add = () =>
  userEvent.click(screen.getByRole("button", { name: "Add to your library" }));

beforeEach(() => vi.clearAllMocks());

describe("CopyToLibrary", () => {
  it.each(["lineups", "sets"] as const)(
    "copies shared %s and opens the copy",
    async (kind) => {
      post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });
      render(<CopyToLibrary kind={kind} token="abc" />);

      await add();

      await waitFor(() =>
        expect(router.push).toHaveBeenCalledWith(`/${kind}/9`),
      );
      expect(post).toHaveBeenCalledWith(`/shared/${kind}/{token}/copy`, {
        params: { path: { token: "abc" } },
      });
      expect(router.refresh).toHaveBeenCalled();
    },
  );

  it("leads to what is already in the library", () => {
    render(<CopyToLibrary kind="sets" token="abc" libraryId="9" />);

    expect(
      screen.getByRole("link", { name: "Open in your library" }),
    ).toHaveAttribute("href", "/sets/9");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("says why it failed", async () => {
    post.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(<CopyToLibrary kind="sets" token="abc" />);

    await add();

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.push).not.toHaveBeenCalled();
  });
});
