import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/lib/auth/session", () => ({
  getCurrentUser: async () => ({ id: "1", username: "alice" }),
}));
vi.mock("@/components/auth/invite-button", () => ({
  InviteButton: () => <button>invite</button>,
}));
vi.mock("@/components/auth/logout-button", () => ({
  LogoutButton: () => <button>logout</button>,
}));

import { Account } from "./account";

describe("Account", () => {
  it("shows who is logged in and the account actions", async () => {
    render(await Account());

    expect(screen.getByText("Signed in as alice")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Practice your lineups" }),
    ).toHaveAttribute("href", "/practice");
    expect(screen.getByRole("link", { name: "Map quiz" })).toHaveAttribute(
      "href",
      "/quiz",
    );
    expect(screen.getByRole("link", { name: "Your progress" })).toHaveAttribute(
      "href",
      "/progress",
    );
    expect(
      screen.getByRole("link", { name: "Browse the maps" }),
    ).toHaveAttribute("href", "/maps");
    expect(screen.getByRole("link", { name: "Your sets" })).toHaveAttribute(
      "href",
      "/sets",
    );
    expect(screen.getByRole("link", { name: "Your teams" })).toHaveAttribute(
      "href",
      "/teams",
    );
    expect(screen.getByRole("link", { name: "Your demos" })).toHaveAttribute(
      "href",
      "/demos",
    );
    expect(screen.getByRole("button", { name: "invite" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "logout" })).toBeInTheDocument();
  });
});
