import { render, screen } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import { expect, it } from "vitest";
import { useOrigin } from "./origin";

const Origin = () => <p>at {useOrigin()}</p>;

it("knows the address only in the browser", () => {
  expect(renderToString(<Origin />)).not.toContain("http");
  render(<Origin />);
  expect(screen.getByText("at http://localhost:3000")).toBeInTheDocument();
});
