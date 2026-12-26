import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { CopyField } from "./copy-field";

const field = (
  <CopyField label="Position" noun="command" value="setpos 1 2 3" />
);
const copy = () => screen.getByRole("button", { name: "Copy: Position" });
const input = () =>
  screen.getByRole<HTMLInputElement>("textbox", { name: "Position" });

describe("CopyField", () => {
  it("copies the text and says so", async () => {
    const user = userEvent.setup(); // brings a clipboard
    render(field);

    await user.click(copy());

    expect(await screen.findByText("The command is copied.")).toHaveRole(
      "status",
    );
    await expect(navigator.clipboard.readText()).resolves.toBe("setpos 1 2 3");
  });

  it("selects the text, and says so when it cannot be copied", async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(
      new Error("not allowed"),
    );
    render(field);

    await user.click(copy());

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "The command could not be copied. Select it and copy it yourself.",
    );
    expect(screen.getByRole("status")).toBeEmptyDOMElement();
    await user.click(input());
    expect(input().selectionEnd! - input().selectionStart!).toBe(
      input().value.length,
    );
  });

  it("does not send the form around it", () => {
    const onSubmit = vi.fn((event: React.FormEvent) => event.preventDefault());
    render(<form onSubmit={onSubmit}>{field}</form>);

    expect(input().form).toBeNull();
    fireEvent.click(copy());
    expect(onSubmit).not.toHaveBeenCalled();
  });
});
