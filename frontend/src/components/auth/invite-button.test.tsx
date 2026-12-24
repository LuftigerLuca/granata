import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));

import { InviteButton } from "./invite-button";

beforeEach(() => vi.clearAllMocks());

describe("InviteButton", () => {
  it("shows the new invitation code once", async () => {
    post.mockResolvedValue({
      data: { code: "fresh-code", expiresAt: "2031-01-09T10:00:00Z" },
      response: { ok: true },
    });
    render(<InviteButton />);
    expect(screen.queryByLabelText("Invitation code")).not.toBeInTheDocument();

    await userEvent.click(
      screen.getByRole("button", { name: "Create invitation" }),
    );

    expect(await screen.findByLabelText("Invitation code")).toHaveValue(
      "fresh-code",
    );
    expect(screen.getByText(/Valid until 2031-01-09/)).toBeInTheDocument();
    expect(post).toHaveBeenCalledWith("/invitations");
  });

  it("shows nothing when the answer has no invitation", async () => {
    post.mockResolvedValue({ response: { ok: true } });
    render(<InviteButton />);

    await userEvent.click(
      screen.getByRole("button", { name: "Create invitation" }),
    );

    await vi.waitFor(() => expect(post).toHaveBeenCalled());
    expect(screen.queryByLabelText("Invitation code")).not.toBeInTheDocument();
  });

  it("shows the error when the invitation cannot be created", async () => {
    post.mockResolvedValue({
      error: { message: "You are not logged in." },
      response: { ok: false },
    });
    render(<InviteButton />);

    await userEvent.click(
      screen.getByRole("button", { name: "Create invitation" }),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "You are not logged in.",
    );
  });

  it("clears an old error when trying again", async () => {
    post.mockResolvedValueOnce({
      error: { message: "Boom." },
      response: { ok: false },
    });
    post.mockResolvedValueOnce({
      data: { code: "fresh-code", expiresAt: "2031-01-09T10:00:00Z" },
      response: { ok: true },
    });
    render(<InviteButton />);
    const button = screen.getByRole("button", { name: "Create invitation" });

    await userEvent.click(button);
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    await userEvent.click(button);

    expect(await screen.findByLabelText("Invitation code")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
