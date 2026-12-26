import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { SideName } from "./side-name";

it("shows each side in its color", () => {
  render(
    <>
      <SideName side="t" />
      <SideName side="ct" />
    </>,
  );

  expect(screen.getByText("T")).toHaveClass("text-side-t");
  expect(screen.getByText("CT")).toHaveClass("text-side-ct");
});
