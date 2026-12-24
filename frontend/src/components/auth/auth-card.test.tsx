import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AuthCard } from "./auth-card";
import { FormError } from "./form-error";

describe("AuthCard", () => {
  it("shows title, description and content", () => {
    render(
      <AuthCard title="Granata" description="Log in to your account.">
        <p>content</p>
      </AuthCard>,
    );

    expect(screen.getByText("Granata")).toBeInTheDocument();
    expect(screen.getByText("Log in to your account.")).toBeInTheDocument();
    expect(screen.getByText("content")).toBeInTheDocument();
  });
});

describe("FormError", () => {
  it("shows the message as an alert", () => {
    render(<FormError message="Something broke." />);
    expect(screen.getByRole("alert")).toHaveTextContent("Something broke.");
  });

  it("renders nothing without a message", () => {
    const { container } = render(<FormError message={null} />);
    expect(container).toBeEmptyDOMElement();
  });
});
