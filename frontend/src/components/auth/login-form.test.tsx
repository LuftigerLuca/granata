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

import { LoginForm } from "./login-form";

const okResponse = { ok: true } as Response;
const failedResponse = { ok: false } as Response;

beforeEach(() => vi.clearAllMocks());

async function fillAndSubmit(username: string, password: string) {
  const user = userEvent.setup();
  render(<LoginForm />);
  if (username) await user.type(screen.getByLabelText("Username"), username);
  if (password) await user.type(screen.getByLabelText("Password"), password);
  await user.click(screen.getByRole("button", { name: "Log in" }));
}

describe("LoginForm", () => {
  it("shows what is wrong without calling the API", async () => {
    await fillAndSubmit("", "");

    expect(await screen.findByText(/3 to 32 characters/)).toBeInTheDocument();
    expect(screen.getByText("Enter your password.")).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("logs in with the normalized username and opens the start page", async () => {
    post.mockResolvedValue({
      data: { id: "1", username: "alice" },
      response: okResponse,
    });

    await fillAndSubmit("  Alice ", "a perfectly fine password");

    await waitFor(() => expect(replace).toHaveBeenCalledWith("/"));
    expect(post).toHaveBeenCalledWith("/auth/login", {
      body: { username: "alice", password: "a perfectly fine password" },
    });
    expect(refresh).toHaveBeenCalled();
  });

  it("leads back to the shared page the visitor came from", async () => {
    window.history.replaceState(null, "", "/login?next=%2Fshared%2Fsets%2Fabc");
    post.mockResolvedValue({ data: {}, response: okResponse });

    await fillAndSubmit("alice", "a perfectly fine password");

    await waitFor(() =>
      expect(replace).toHaveBeenCalledWith("/shared/sets/abc"),
    );
    window.history.replaceState(null, "", "/");
  });

  it("shows the message of the backend when the login is refused", async () => {
    post.mockResolvedValue({
      error: {
        code: "invalid_credentials",
        message: "Wrong username or password.",
      },
      response: failedResponse,
    });

    await fillAndSubmit("alice", "wrong password");

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Wrong username or password.",
    );
    expect(replace).not.toHaveBeenCalled();
  });

  it("shows a message when the server cannot be reached", async () => {
    post.mockRejectedValue(new TypeError("fetch failed"));

    await fillAndSubmit("alice", "a perfectly fine password");

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "The server is not reachable.",
    );
  });

  it("clears an old error when submitting again", async () => {
    const user = userEvent.setup();
    post.mockResolvedValueOnce({
      error: { message: "Wrong username or password." },
      response: failedResponse,
    });
    post.mockResolvedValueOnce({ data: {}, response: okResponse });
    render(<LoginForm />);
    await user.type(screen.getByLabelText("Username"), "alice");
    await user.type(screen.getByLabelText("Password"), "pw");

    await user.click(screen.getByRole("button", { name: "Log in" }));
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Log in" }));

    await waitFor(() =>
      expect(screen.queryByRole("alert")).not.toBeInTheDocument(),
    );
  });
});
