import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));

import { ResetPasswordForm } from "./reset-password-form";

const PASSWORD = "a perfectly fine password";

async function submit(password: string) {
  render(<ResetPasswordForm />);
  await userEvent.type(screen.getByLabelText("New password"), password);
  await userEvent.click(screen.getByRole("button", { name: "Set password" }));
}

beforeEach(() => {
  vi.clearAllMocks();
  window.location.hash = "#the-token";
});
afterEach(() => {
  window.location.hash = "";
});

describe("ResetPasswordForm", () => {
  it("sets the password with the token of the link", async () => {
    post.mockResolvedValue({ response: { ok: true } });
    await submit(PASSWORD);

    expect(await screen.findByRole("status")).toHaveTextContent(
      "Your new password is set",
    );
    expect(post).toHaveBeenCalledWith("/auth/reset-password", {
      body: { token: "the-token", password: PASSWORD },
    });
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute(
      "href",
      "/login",
    );
  });

  it("refuses a short password without calling the API", async () => {
    await submit("short");

    expect(
      await screen.findByText("Use at least 12 characters."),
    ).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("says why the link does not work", async () => {
    post.mockResolvedValue({
      error: { code: "invalid_reset", message: "This link is expired." },
      response: { ok: false },
    });
    await submit(PASSWORD);

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "This link is expired.",
    );
    expect(screen.getByLabelText("New password")).toBeInTheDocument();
  });
});
