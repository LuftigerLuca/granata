import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { LineupScreenshots } from "./lineup-screenshots";

const screenshots = ["a", "b", "c"].map((id) => ({ id, url: `/media/${id}` }));

const thumbnail = (number: number) =>
  screen.getByRole("button", {
    name: `Screenshot ${number}, opens in full size`,
  });
const button = (name: string) => screen.getByRole("button", { name });

/** Expects the popup to show one screenshot, by its number and its picture. */
function expectShown(number: number, src: string) {
  const dialog = within(screen.getByRole("dialog", { name: "Screenshots" }));
  expect(
    dialog.getByRole("img", { name: `Screenshot ${number}` }),
  ).toHaveAttribute("src", src);
  expect(dialog.getByRole("status")).toHaveTextContent(
    `${number} / 3Screenshot ${number} of 3`,
  );
}

describe("LineupScreenshots", () => {
  it("opens the screenshot that was clicked and pages with the buttons", async () => {
    const user = userEvent.setup();
    render(<LineupScreenshots screenshots={screenshots} />);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByRole("link")).toBeNull();

    await user.click(thumbnail(2));
    expectShown(2, "/media/b");
    expect(button("Previous screenshot")).not.toHaveAttribute(
      "aria-disabled",
      "true",
    );

    await user.click(button("Next screenshot"));
    expectShown(3, "/media/c");
    expect(button("Next screenshot")).toHaveAttribute("aria-disabled", "true");
    // The focus stays, so the arrow keys still work.
    expect(button("Next screenshot")).toHaveFocus();

    await user.click(button("Previous screenshot"));
    await user.click(button("Previous screenshot"));
    expectShown(1, "/media/a");
    expect(button("Previous screenshot")).toHaveAttribute(
      "aria-disabled",
      "true",
    );
  });

  it("pages with the arrow keys and stops at both ends", async () => {
    const user = userEvent.setup();
    render(<LineupScreenshots screenshots={screenshots} />);
    await user.click(thumbnail(2));

    await user.keyboard("{ArrowRight}{ArrowRight}");
    expectShown(3, "/media/c");
    await user.keyboard("{ArrowLeft}");
    expectShown(2, "/media/b");
    await user.keyboard("{ArrowLeft}{ArrowLeft}");
    expectShown(1, "/media/a");
    // These are shortcuts of the browser.
    await user.keyboard("{Alt>}{ArrowRight}{/Alt}{Meta>}{ArrowRight}{/Meta}");
    expectShown(1, "/media/a");
  });

  it("returns the focus to the screenshot that was clicked", async () => {
    const user = userEvent.setup();
    render(<LineupScreenshots screenshots={screenshots} />);

    await user.click(thumbnail(2));
    await user.keyboard("{ArrowRight}{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() => expect(thumbnail(2)).toHaveFocus());

    await user.click(thumbnail(1));
    expectShown(1, "/media/a");
    await user.click(button("Close"));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await waitFor(() => expect(thumbnail(1)).toHaveFocus());
  });

  it("has nothing to page through with a single screenshot", async () => {
    const user = userEvent.setup();
    render(<LineupScreenshots screenshots={screenshots.slice(0, 1)} />);

    await user.click(thumbnail(1));
    expect(screen.getByRole("img", { name: "Screenshot 1" })).toBeVisible();
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.queryByRole("button", { name: /screenshot$/ })).toBeNull();
    expect(button("Close")).toBeVisible();
  });
});
