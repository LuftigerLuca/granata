import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import Home from "./page";

describe("Home", () => {
  it("shows the app name and its purpose", () => {
    render(<Home />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Granata" }),
    ).toBeInTheDocument();
    expect(screen.getByText(/grenade lineups/i)).toBeInTheDocument();
  });
});
