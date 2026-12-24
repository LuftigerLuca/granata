import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/components/account", () => ({ Account: () => <p>account card</p> }));
vi.mock("@/components/auth/login-form", () => ({
  LoginForm: () => <p>login form</p>,
}));
vi.mock("@/components/auth/register-form", () => ({
  RegisterForm: () => <p>register form</p>,
}));

import Home from "./page";
import LoginPage from "./login/page";
import RegisterPage from "./register/page";

describe("pages", () => {
  it("the start page shows the account card", () => {
    render(<Home />);
    expect(screen.getByText("account card")).toBeInTheDocument();
  });

  it("the login page shows the form and links to the registration", () => {
    render(<LoginPage />);

    expect(screen.getByText("login form")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Create an account" }),
    ).toHaveAttribute("href", "/register");
  });

  it("the registration page shows the form and links to the login", () => {
    render(<RegisterPage />);

    expect(screen.getByText("register form")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute(
      "href",
      "/login",
    );
  });
});
