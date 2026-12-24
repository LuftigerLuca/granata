import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const replace = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace, refresh }) }));

import { LogoutButton } from "./logout-button";

beforeEach(() => vi.clearAllMocks());

describe("LogoutButton", () => {
  it("ends the session and opens the login page", async () => {
    post.mockResolvedValue({ response: { ok: true } });
    render(<LogoutButton />);

    await userEvent.click(screen.getByRole("button", { name: "Log out" }));

    await waitFor(() => expect(replace).toHaveBeenCalledWith("/login"));
    expect(post).toHaveBeenCalledWith("/auth/logout");
    expect(refresh).toHaveBeenCalled();
  });

  it("stays on the page and says so when the server cannot be reached", async () => {
    post.mockRejectedValue(new TypeError("fetch failed"));
    render(<LogoutButton />);

    await userEvent.click(screen.getByRole("button", { name: "Log out" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "The server is not reachable.",
    );
    expect(replace).not.toHaveBeenCalled();
  });
});
