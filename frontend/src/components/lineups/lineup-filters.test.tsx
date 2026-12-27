import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  NO_FILTERS,
  type LineupFilters as Filters,
} from "@/lib/lineups/filters";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

import { LineupFilters } from "./lineup-filters";

const filters: Filters = {
  types: ["smoke"],
  side: "t",
  tags: ["mid"],
  q: "pipe",
  mine: true,
  favorites: true,
};
const ui = (current: Filters, count = 2) => (
  <LineupFilters
    path="/maps/nuke"
    filters={current}
    tags={["exec", "mid"]}
    count={count}
  />
);
const button = (name: string) => screen.getByRole("button", { name });
const search = () => screen.getByRole("searchbox");
const expectUrl = (url: string) =>
  expect(replace).toHaveBeenLastCalledWith(url, { scroll: false });

beforeEach(() => vi.clearAllMocks());

describe("LineupFilters", () => {
  it("shows the filters of the URL and the number of matches", () => {
    render(ui(filters));

    expect(button("Smoke")).toHaveAttribute("aria-pressed", "true");
    expect(button("Flash")).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByRole("combobox", { name: "Side" })).toHaveValue("t");
    expect(button("mid")).toHaveAttribute("aria-pressed", "true");
    expect(button("exec")).toHaveAttribute("aria-pressed", "false");
    expect(search()).toHaveValue("pipe");
    expect(screen.getByRole("status")).toHaveTextContent("2 lineups");
  });

  it("adds and removes grenade types and tags", async () => {
    render(ui({ ...NO_FILTERS, types: ["smoke"], tags: ["mid"] }));

    await userEvent.click(button("HE grenade"));
    expectUrl("/maps/nuke?type=smoke&type=he&tag=mid");
    await userEvent.click(button("Smoke"));
    expectUrl("/maps/nuke?tag=mid");
    await userEvent.click(button("exec"));
    expectUrl("/maps/nuke?type=smoke&tag=mid&tag=exec");
    await userEvent.click(button("mid"));
    expectUrl("/maps/nuke?type=smoke");
  });

  it("changes the side", async () => {
    render(ui({ ...NO_FILTERS, side: "t" }));
    const side = screen.getByRole("combobox", { name: "Side" });

    await userEvent.selectOptions(side, "CT");
    expectUrl("/maps/nuke?side=ct");
    await userEvent.selectOptions(side, "Both sides");
    expectUrl("/maps/nuke");
  });

  it("shows only the own lineups and all again", async () => {
    const { rerender } = render(ui(NO_FILTERS));
    expect(button("Only mine")).toHaveAttribute("aria-pressed", "false");

    await userEvent.click(button("Only mine"));
    expectUrl("/maps/nuke?mine=1");

    rerender(ui({ ...NO_FILTERS, mine: true }));
    expect(button("Only mine")).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(button("Only mine"));
    expectUrl("/maps/nuke");
  });

  it("shows only the favorites and all again", async () => {
    const { rerender } = render(ui({ ...NO_FILTERS, mine: true }));
    expect(button("Only favorites")).toHaveAttribute("aria-pressed", "false");

    await userEvent.click(button("Only favorites"));
    expectUrl("/maps/nuke?mine=1&favorites=1");

    rerender(ui({ ...NO_FILTERS, favorites: true }));
    expect(button("Only favorites")).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(button("Only favorites"));
    expectUrl("/maps/nuke");
  });

  it("searches when the form is sent", async () => {
    render(ui(NO_FILTERS));

    await userEvent.type(search(), " vent ");
    expect(replace).not.toHaveBeenCalled();
    await userEvent.keyboard("{Enter}");

    expectUrl("/maps/nuke?q=vent");
  });

  it("follows the search text of the URL", () => {
    const { rerender } = render(ui(filters));

    rerender(ui(NO_FILTERS));

    expect(search()).toHaveValue("");
  });

  it("resets all filters, and only offers that when there are some", async () => {
    const { rerender } = render(ui(filters, 1));
    expect(screen.getByRole("status")).toHaveTextContent("1 lineup");

    await userEvent.click(button("Reset filters"));
    expectUrl("/maps/nuke");

    rerender(ui(NO_FILTERS));
    expect(
      screen.queryByRole("button", { name: "Reset filters" }),
    ).not.toBeInTheDocument();
  });

  it("offers a tag of the URL that no lineup on the map has", () => {
    render(ui({ ...NO_FILTERS, tags: ["banana"] }));

    expect(
      within(screen.getByRole("group", { name: "Tags" }))
        .getAllByRole("button")
        .map((tag) => tag.textContent),
    ).toEqual(["banana", "exec", "mid"]);
  });

  it("has no tag choice without tags", () => {
    render(
      <LineupFilters
        path="/maps/nuke"
        filters={NO_FILTERS}
        tags={[]}
        count={0}
      />,
    );

    expect(
      screen.queryByRole("group", { name: "Tags" }),
    ).not.toBeInTheDocument();
  });
});
