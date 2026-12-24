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

import { RegisterForm } from "./register-form";

const okResponse = { ok: true } as Response;
const failedResponse = { ok: false } as Response;

beforeEach(() => vi.clearAllMocks());

async function fillAndSubmit(code: string, username: string, password: string) {
  const user = userEvent.setup();
  render(<RegisterForm />);
  if (code) await user.type(screen.getByLabelText("Invitation code"), code);
  if (username) await user.type(screen.getByLabelText("Username"), username);
  if (password) await user.type(screen.getByLabelText("Password"), password);
  await user.click(screen.getByRole("button", { name: "Create account" }));
}

describe("RegisterForm", () => {
  it("shows what is wrong without calling the API", async () => {
    await fillAndSubmit("", "ab", "short");

    expect(
      await screen.findByText("Enter your invitation code."),
    ).toBeInTheDocument();
    expect(screen.getByText(/3 to 32 characters/)).toBeInTheDocument();
    expect(screen.getByText("Use at least 12 characters.")).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("rejects a password that is too long", async () => {
    await fillAndSubmit("code", "alice", "p".repeat(129));

    expect(
      await screen.findByText("Use at most 128 characters."),
    ).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("registers and opens the start page", async () => {
    post.mockResolvedValue({
      data: { id: "1", username: "alice" },
      response: okResponse,
    });

    await fillAndSubmit(" the-code ", "Alice", "a perfectly fine password");

    await waitFor(() => expect(replace).toHaveBeenCalledWith("/"));
    expect(post).toHaveBeenCalledWith("/auth/register", {
      body: {
        username: "alice",
        password: "a perfectly fine password",
        invitationCode: "the-code",
      },
    });
    expect(refresh).toHaveBeenCalled();
  });

  it("shows the message of the backend when the registration is refused", async () => {
    post.mockResolvedValue({
      error: {
        code: "invalid_invitation",
        message: "The invitation code is unknown, expired or already used.",
      },
      response: failedResponse,
    });

    await fillAndSubmit("used-code", "alice", "a perfectly fine password");

    expect(await screen.findByRole("alert")).toHaveTextContent("already used");
    expect(replace).not.toHaveBeenCalled();
  });
});
