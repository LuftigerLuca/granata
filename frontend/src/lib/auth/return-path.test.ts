import { describe, expect, it } from "vitest";
import { loginPath, returnPath } from "./return-path";

describe("the way back after the login", () => {
  it.each(["/shared/lineups/ABC23", "/shared/sets/ABC23/lineups/1f-2e"])(
    "leads to %s",
    (path) => {
      const login = new URL(loginPath(path), "http://localhost");

      expect(login.pathname).toBe("/login");
      expect(returnPath(login.search)).toBe(path);
    },
  );

  it.each([
    "/",
    "/maps",
    "//evil.example",
    "https://evil.example/shared/sets/a",
    "/shared/sets/../../maps",
    "/shared/sets/a?b=c",
  ])("does not lead to %s", (path) => {
    expect(loginPath(path)).toBe("/login");
    expect(returnPath(`?next=${encodeURIComponent(path)}`)).toBe("/");
  });

  it("is the start page without a page to go back to", () => {
    expect(returnPath("")).toBe("/");
  });
});
