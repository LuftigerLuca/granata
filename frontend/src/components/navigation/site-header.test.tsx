import { act, render, screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const usePathname = vi.fn();
const findCurrentUser = vi.fn();
vi.mock("next/navigation", () => ({ usePathname: () => usePathname() }));
vi.mock("@/lib/auth/session", () => ({
  findCurrentUser: () => findCurrentUser(),
}));
vi.mock("@/components/auth/logout-button", () => ({
  LogoutButton: () => <button>logout</button>,
}));

import AppLayout from "@/app/(app)/layout";
import { NavList } from "./nav-links";

async function renderLayout() {
  await act(async () => {
    render(
      <AppLayout params={Promise.resolve({})}>
        <main>the page</main>
      </AppLayout>,
    );
  });
}
const marked = () =>
  within(screen.getByRole("navigation", { name: "Main" }))
    .getAllByRole("link")
    .filter((link) => link.hasAttribute("aria-current"))
    .map((link) => [link.textContent, link.getAttribute("aria-current")]);

beforeEach(() => {
  usePathname.mockReturnValue("/");
  findCurrentUser.mockResolvedValue({ id: "1", username: "alice" });
});

describe("the header", () => {
  it("leads to every area, home and out", async () => {
    await renderLayout();

    expect(
      within(screen.getByRole("navigation"))
        .getAllByRole("link")
        .map((link) => [link.textContent, link.getAttribute("href")]),
    ).toEqual([
      ["Maps", "/maps"],
      ["Sets", "/sets"],
      ["Strats", "/strats"],
      ["Demos", "/demos"],
    ]);
    expect(marked()).toEqual([]);
    expect(screen.getByRole("link", { name: "Granata" })).toHaveAttribute(
      "href",
      "/",
    );
    expect(screen.getByText("alice")).toHaveTextContent("Signed in as alice");
    expect(screen.getByRole("button", { name: "logout" })).toBeInTheDocument();
  });

  it("can be skipped", async () => {
    await renderLayout();

    expect(
      screen.getByRole("link", { name: "Skip to content" }),
    ).toHaveAttribute("href", "#content");
    expect(document.getElementById("content")).toContainElement(
      screen.getByText("the page"),
    );
  });

  it.each([
    ["/sets", [["Sets", "page"]]],
    ["/sets/7/edit", [["Sets", "true"]]],
    ["/lineups/7", [["Maps", "true"]]],
    ["/setsuna", []],
  ])("marks the area of %s", async (path, expected) => {
    usePathname.mockReturnValue(path);
    await renderLayout();

    expect(marked()).toEqual(expected);
  });

  it("marks nothing before the path is known", () => {
    render(
      <nav aria-label="Main">
        <NavList />
      </nav>,
    );

    expect(marked()).toEqual([]);
  });

  it("has no way to the admin area for a user", async () => {
    await renderLayout();

    expect(screen.queryByRole("link", { name: "Admin" })).toBeNull();
  });

  it.each([
    ["/", null],
    ["/admin", "page"],
    ["/admin/demos", "true"],
  ])("leads admins to their area from %s", async (path, current) => {
    usePathname.mockReturnValue(path);
    findCurrentUser.mockResolvedValue({
      id: "1",
      username: "alice",
      admin: true,
    });
    await renderLayout();

    const link = screen.getByRole("link", { name: "Admin" });
    expect(link).toHaveAttribute("href", "/admin");
    expect(link.getAttribute("aria-current")).toBe(current);
  });

  it("has no name without a valid session", async () => {
    findCurrentUser.mockResolvedValue(undefined);
    await renderLayout();

    expect(screen.queryByText(/Signed in as/)).toBeNull();
  });
});
