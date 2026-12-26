import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

import { StratFilters } from "./strat-filters";

const maps = [{ slug: "nuke", name: "Nuke" }];
const select = (name: string) => screen.getByRole("combobox", { name });
const expectUrl = (url: string) =>
  expect(replace).toHaveBeenLastCalledWith(url, { scroll: false });

beforeEach(() => vi.clearAllMocks());

it("puts the chosen map and side into the URL", async () => {
  render(<StratFilters filters={{}} maps={maps} />);

  await userEvent.selectOptions(select("Only this map"), "Nuke");
  expectUrl("/strats?map=nuke");
  await userEvent.selectOptions(select("Only this side"), "CT");
  expectUrl("/strats?side=ct");
});

it("shows the filters of the URL and removes them", async () => {
  render(<StratFilters filters={{ map: "nuke", side: "t" }} maps={maps} />);
  expect(select("Only this map")).toHaveValue("nuke");
  expect(select("Only this side")).toHaveValue("t");

  await userEvent.selectOptions(select("Only this map"), "All maps");
  expectUrl("/strats?side=t");
  await userEvent.selectOptions(select("Only this side"), "Both sides");
  expectUrl("/strats?map=nuke");
});
