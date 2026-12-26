import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Team, TeamMember } from "@/lib/teams/schema";

const api = { POST: vi.fn(), PUT: vi.fn(), DELETE: vi.fn() };
const router = { push: vi.fn(), refresh: vi.fn() };
const getTeams = vi.fn();
const getTeam = vi.fn();
const getSets = vi.fn();
vi.mock("@/lib/sets/queries", () => ({ getSets: () => getSets() }));
vi.mock("@/lib/api/client", () => ({ createApiClient: () => api }));
vi.mock("next/navigation", () => ({ useRouter: () => router }));
vi.mock("@/lib/teams/queries", () => ({
  getTeams: () => getTeams(),
  getTeam: (id: string) => getTeam(id),
}));
vi.mock("@/lib/auth/session", () => ({
  getCurrentUser: async () => ({ id: "b", username: "bobby" }),
}));

import { TeamForm } from "./team-form";
import { TeamContent, TeamList } from "./team-page-content";

const team: Team = {
  id: "7",
  name: "Five Stack",
  role: "owner",
  memberCount: 2,
  createdAt: "",
};
const members: TeamMember[] = [
  { userId: "a", username: "alice", role: "owner" },
  { userId: "b", username: "bobby", role: "viewer" },
];
const params = Promise.resolve({ id: "7" });
const works = { data: { id: "9" }, response: { ok: true } };
const fails = { error: { message: "no luck" }, response: { ok: false } };

const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));
const confirm = async (name: string) =>
  userEvent.click(
    within(await screen.findByRole("alertdialog")).getByRole("button", {
      name,
    }),
  );
async function renderTeam(role: Team["role"]) {
  getTeam.mockResolvedValue({ team: { ...team, role }, members });
  render(await TeamContent({ params }));
}

beforeEach(() => {
  vi.clearAllMocks();
  getSets.mockResolvedValue([]);
  for (const method of Object.values(api)) {
    method.mockResolvedValue(works);
  }
});

describe("TeamList", () => {
  it("links to the teams with their size and the own role", async () => {
    getTeams.mockResolvedValue([
      team,
      { ...team, id: "8", name: "Aim Club", role: "viewer", memberCount: 1 },
    ]);
    render(await TeamList());

    const links = screen.getAllByRole("link");
    expect(links[0]).toHaveAttribute("href", "/teams/7");
    expect(links[0]).toHaveTextContent("Five Stack2 members · Owner");
    expect(links[1]).toHaveTextContent("Aim Club1 member · Can view");
  });

  it("says when there are none", async () => {
    getTeams.mockResolvedValue([]);
    render(await TeamList());

    expect(screen.getByText("You are in no team yet.")).toBeInTheDocument();
  });
});

describe("a new team", () => {
  it("is created and opened", async () => {
    render(<TeamForm />);
    await userEvent.type(screen.getByLabelText("Name"), " Six ");
    await click("Create team");

    expect(api.POST).toHaveBeenCalledWith("/teams", { body: { name: "Six" } });
    expect(router.push).toHaveBeenCalledWith("/teams/9");
    expect(router.refresh).toHaveBeenCalled();
    expect(screen.getByLabelText("Name")).toHaveValue("");
  });

  it("needs a name", async () => {
    render(<TeamForm />);
    await click("Create team");
    expect(await screen.findByText("Enter a name.")).toBeVisible();

    await userEvent.type(screen.getByLabelText("Name"), "x".repeat(121));
    await click("Create team");
    expect(
      await screen.findByText("Use at most 120 characters."),
    ).toBeVisible();
    expect(api.POST).not.toHaveBeenCalled();
  });

  it("says why it failed", async () => {
    api.POST.mockResolvedValue(fails);
    render(<TeamForm />);
    await userEvent.type(screen.getByLabelText("Name"), "Six");
    await click("Create team");

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.push).not.toHaveBeenCalled();
  });
});

describe("the page of a team for its owner", () => {
  it("adds a member", async () => {
    await renderTeam("owner");
    expect(getTeam).toHaveBeenCalledWith("7");
    expect(
      screen.getByRole("heading", { level: 1, name: "Five Stack" }),
    ).toBeInTheDocument();

    await click("Add member");
    expect(await screen.findByText("Enter a username.")).toBeVisible();
    await userEvent.type(screen.getByLabelText("Username"), " carol ");
    await userEvent.selectOptions(screen.getByLabelText("Role"), "Can edit");
    await click("Add member");

    expect(api.POST).toHaveBeenCalledExactlyOnceWith("/teams/{id}/members", {
      params: { path: { id: "7" } },
      body: { username: "carol", role: "editor" },
    });
    expect(router.refresh).toHaveBeenCalled();
    expect(screen.getByLabelText("Username")).toHaveValue("");
  });

  it("says why somebody cannot be added", async () => {
    api.POST.mockResolvedValue(fails);
    await renderTeam("owner");
    await userEvent.type(screen.getByLabelText("Username"), "nobody");
    await click("Add member");

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(screen.getByLabelText("Username")).toHaveValue("nobody");
  });

  it("changes the role of the others only", async () => {
    await renderTeam("owner");
    expect(screen.queryByLabelText("Role of alice")).not.toBeInTheDocument();
    const role = screen.getByLabelText("Role of bobby");
    await userEvent.selectOptions(role, "Can edit");

    const path = { id: "7", userId: "b" };
    expect(api.PUT).toHaveBeenCalledWith("/teams/{id}/members/{userId}", {
      params: { path },
      body: { role: "editor" },
    });
    expect(router.refresh).toHaveBeenCalledOnce();

    api.PUT.mockResolvedValue(fails);
    await userEvent.selectOptions(role, "Can edit");
    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.refresh).toHaveBeenCalledOnce();
  });

  it("removes a member after a confirmation", async () => {
    await renderTeam("owner");
    await click("Remove bobby");
    expect(api.DELETE).not.toHaveBeenCalled();
    await confirm("Remove");

    expect(api.DELETE).toHaveBeenCalledWith("/teams/{id}/members/{userId}", {
      params: { path: { id: "7", userId: "b" } },
    });
    await waitFor(() => expect(router.refresh).toHaveBeenCalled());
    expect(router.push).not.toHaveBeenCalled();
  });

  it("renames the team", async () => {
    await renderTeam("owner");
    const name = screen.getByLabelText("Name of the team");
    expect(name).toHaveValue("Five Stack");
    await userEvent.type(name, "!");
    await click("Rename");

    expect(api.PUT).toHaveBeenCalledWith("/teams/{id}", {
      params: { path: { id: "7" } },
      body: { name: "Five Stack!" },
    });
    expect(router.refresh).toHaveBeenCalledOnce();

    api.PUT.mockResolvedValue(fails);
    await click("Rename");
    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.refresh).toHaveBeenCalledOnce();
  });

  it("deletes the team", async () => {
    await renderTeam("owner");
    await click("Delete team");
    await confirm("Delete");

    expect(api.DELETE).toHaveBeenCalledWith("/teams/{id}", {
      params: { path: { id: "7" } },
    });
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/teams"));
  });
});

describe("the sets of a team", () => {
  it("are linked, without the other sets of the visitor", async () => {
    getSets.mockResolvedValue([
      { id: "1", name: "A execute", lineupCount: 2, team: { id: "7" } },
      { id: "2", name: "Private", lineupCount: 0 },
    ]);
    await renderTeam("viewer");

    const sets = within(screen.getByRole("region", { name: "Sets" }));
    expect(sets.getByRole("link")).toHaveAttribute("href", "/sets/1");
  });

  it("can be none", async () => {
    await renderTeam("viewer");

    expect(screen.getByText(/There are no sets yet/)).toBeInTheDocument();
  });
});

describe("the page of a team for the other members", () => {
  it("only shows who is in it", async () => {
    await renderTeam("editor");

    const items = screen.getAllByRole("listitem");
    expect(items[0]).toHaveTextContent("aliceOwner");
    expect(items[1]).toHaveTextContent("bobbyCan view");
    expect(screen.getAllByRole("button")).toHaveLength(1);
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });

  it("lets them leave", async () => {
    await renderTeam("viewer");
    await click("Leave team");
    await confirm("Leave");

    expect(api.DELETE).toHaveBeenCalledWith("/teams/{id}/members/{userId}", {
      params: { path: { id: "7", userId: "b" } },
    });
    await waitFor(() => expect(router.push).toHaveBeenCalledWith("/teams"));
  });
});
