import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Lineup } from "@/lib/lineups/schema";

const put = vi.fn();
const del = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ PUT: put, DELETE: del }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));
vi.mock("@/components/lineups/lineup-progress", () => ({
  LineupProgress: ({ lineup }: { lineup: { title: string } }) => (
    <span>progress of {lineup.title}</span>
  ),
}));

import { SetLineups } from "./set-lineups";

const lineup = (id: string, map = "mirage") =>
  ({ id, map, title: `Lineup ${id}`, grenadeType: "smoke" }) as Lineup;
const [a, b, c] = [lineup("a"), lineup("b"), lineup("c", "nuke")];
const maps = [
  { slug: "ancient", name: "Ancient" },
  { slug: "mirage", name: "Mirage" },
  { slug: "nuke", name: "Nuke" },
];

const ui = (lineups: Lineup[], library: Lineup[], editable = true) => (
  <SetLineups
    setId="7"
    lineups={lineups}
    library={library}
    maps={maps}
    editable={editable}
  />
);
const button = (name: string) => screen.getByRole("button", { name });
const select = () => screen.getByRole("combobox", { name: "Add a lineup" });

beforeEach(() => {
  vi.clearAllMocks();
  put.mockResolvedValue({ response: { ok: true } });
  del.mockResolvedValue({ response: { ok: true } });
});

describe("the lineups of a set", () => {
  it("are listed in order with their map", () => {
    render(ui([c, a], [a, b, c]));

    const items = within(screen.getByRole("list")).getAllByRole("listitem");
    expect(items[0]).toHaveTextContent("Lineup cNukeprogress of Lineup c");
    expect(items[1]).toHaveTextContent("Lineup aMirage");
    expect(screen.getByRole("link", { name: "Lineup c" })).toHaveAttribute(
      "href",
      "/lineups/c",
    );
  });

  it("can only be read without the right to edit", () => {
    render(ui([{ ...a, owner: "bobby" }], [b], false));

    expect(screen.getByRole("listitem")).toHaveTextContent(
      "Lineup aMirage · by bobbyprogress of Lineup a",
    );
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.queryByRole("combobox")).toBeNull();
  });

  it("can be moved up and down, except at the ends", async () => {
    render(ui([a, b, c], []));
    expect(button("Move Lineup a up")).toBeDisabled();
    expect(button("Move Lineup c down")).toBeDisabled();

    await userEvent.click(button("Move Lineup c up"));
    expect(put).toHaveBeenLastCalledWith("/sets/{id}/lineups", {
      params: { path: { id: "7" } },
      body: { lineupIds: ["a", "c", "b"] },
    });
    // Clicks are ignored until the previous change is done.
    await waitFor(() =>
      expect(screen.getByRole("region")).toHaveAttribute("aria-busy", "false"),
    );
    await userEvent.click(button("Move Lineup a down"));
    expect(put).toHaveBeenLastCalledWith("/sets/{id}/lineups", {
      params: { path: { id: "7" } },
      body: { lineupIds: ["b", "a", "c"] },
    });
    await waitFor(() => expect(refresh).toHaveBeenCalledTimes(2));
  });

  it("can be taken out", async () => {
    render(ui([a], [a]));

    await userEvent.click(button("Remove Lineup a from the set"));

    expect(del).toHaveBeenCalledWith("/sets/{id}/lineups/{lineupId}", {
      params: { path: { id: "7", lineupId: "a" } },
    });
    expect(refresh).toHaveBeenCalled();
  });

  it("change one at a time", async () => {
    let finish: (result: unknown) => void = () => {};
    del.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    render(ui([a, b], []));

    await userEvent.click(button("Remove Lineup a from the set"));
    await userEvent.click(button("Remove Lineup b from the set"));
    expect(del).toHaveBeenCalledTimes(1);

    finish({ response: { ok: true } });
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });

  it("say why a change failed", async () => {
    del.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    render(ui([a], [a]));

    await userEvent.click(button("Remove Lineup a from the set"));

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(refresh).not.toHaveBeenCalled();
  });
});

describe("adding a lineup", () => {
  it("offers the lineups that are not in the set by map", async () => {
    const { rerender } = render(ui([a], [a, b, { ...c, owner: "bobby" }]));
    expect(button("Add")).toBeDisabled();
    expect(
      within(select())
        .getAllByRole("group")
        .map((group) => group.getAttribute("label")),
    ).toEqual(["Mirage", "Nuke"]);
    expect(
      within(select())
        .getAllByRole("option")
        .map((option) => option.textContent),
    ).toEqual(["Choose a lineup", "Lineup b", "Lineup c (by bobby)"]);

    await userEvent.selectOptions(select(), "Lineup b");
    await userEvent.click(button("Add"));

    expect(put).toHaveBeenCalledWith("/sets/{id}/lineups/{lineupId}", {
      params: { path: { id: "7", lineupId: "b" } },
    });
    expect(refresh).toHaveBeenCalled();

    // The server answers with the new list; the choice starts over.
    rerender(ui([a, b], [a, b, c]));
    expect(select()).toHaveValue("");
    expect(button("Add")).toBeDisabled();
  });

  it("says when there is nothing to add", () => {
    const { rerender } = render(ui([], []));
    expect(screen.getByText(/no lineups in this set/)).toBeInTheDocument();
    expect(screen.getByText(/There are no lineups yet/)).toBeInTheDocument();
    expect(select()).toBeDisabled();

    rerender(ui([a], [a]));
    expect(screen.getByText(/All lineups are in this set/)).toBeInTheDocument();
  });

  it("stops at 100 lineups", () => {
    const many = Array.from({ length: 100 }, (_, i) => lineup(String(i)));
    render(ui(many, [...many, a]));

    expect(select()).toBeDisabled();
    expect(screen.getByText("A set can have 100 lineups.")).toBeInTheDocument();
  });
});
