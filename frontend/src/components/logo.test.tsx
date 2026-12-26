import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Logo } from "./logo";

describe("Logo", () => {
  it("is hidden from screen readers, because the name is next to it", () => {
    const { container } = render(<Logo className="size-10" />);

    const logo = container.querySelector("svg");
    expect(logo).toHaveAttribute("aria-hidden", "true");
    expect(logo).toHaveClass("size-10");
    expect(logo).not.toHaveClass("size-8");
  });
});
