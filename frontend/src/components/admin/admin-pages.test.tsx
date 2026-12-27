import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Account } from "@/lib/admin/queries";

const api = { POST: vi.fn(), PATCH: vi.fn(), PUT: vi.fn(), DELETE: vi.fn() };
const refresh = vi.fn();
const usePathname = vi.fn();
const queries = {
  getAccounts: vi.fn(),
  getInvitations: vi.fn(),
  getAllDemos: vi.fn(),
  getStorage: vi.fn(),
  getMapPool: vi.fn(),
  getAllTags: vi.fn(),
};
vi.mock("@/lib/api/client", () => ({ createApiClient: () => api }));
vi.mock("next/navigation", () => ({
  useRouter: () => ({ refresh }),
  usePathname: () => usePathname(),
}));
vi.mock("@/lib/auth/session", () => ({
  getCurrentUser: async () => ({ id: "1", username: "alice", admin: true }),
}));
vi.mock("@/lib/admin/queries", () => ({
  getAccounts: () => queries.getAccounts(),
  getInvitations: () => queries.getInvitations(),
  getAllDemos: () => queries.getAllDemos(),
  getStorage: () => queries.getStorage(),
  getMapPool: () => queries.getMapPool(),
  getAllTags: () => queries.getAllTags(),
}));

import {
  AccountsContent,
  AllDemosContent,
  InvitationsContent,
  MapsAndTagsContent,
} from "./admin-page-content";
import { AccountList } from "./account-list";

const ok = { response: { ok: true } };
const refused = (code: string, message: string) => ({
  error: { code, message },
  response: { ok: false },
});

const account = (values: Partial<Account>): Account => ({
  id: "1",
  username: "alice",
  admin: false,
  blocked: false,
  createdAt: "2031-02-03T04:05:06Z",
  lineups: 0,
  sets: 0,
  strats: 0,
  ...values,
});
const alice = account({ admin: true });
const bobby = account({
  id: "2",
  username: "bobby",
  invitedBy: "alice",
  lineups: 1,
  sets: 2,
});
const carol = account({ id: "3", username: "carol", blocked: true });

const row = (name: string) => within(screen.getByRole("listitem", { name }));
const click = (name: string) =>
  userEvent.click(screen.getByRole("button", { name }));
const dialog = () => screen.getByRole("alertdialog");

beforeEach(() => {
  vi.resetAllMocks();
  usePathname.mockReturnValue("/admin");
  for (const method of Object.values(api)) {
    method.mockResolvedValue(ok);
  }
  queries.getAccounts.mockResolvedValue([alice, bobby, carol]);
  queries.getInvitations.mockResolvedValue([]);
  queries.getAllDemos.mockResolvedValue([]);
  queries.getStorage.mockResolvedValue({
    screenshots: 1_500_000,
    demos: 0,
    database: 9_000_000,
  });
  queries.getMapPool.mockResolvedValue([
    { id: "1", slug: "nuke", name: "Nuke", active: true },
    { id: "2", slug: "train", name: "Train", active: false },
  ]);
  queries.getAllTags.mockResolvedValue([]);
});

describe("the accounts", () => {
  it("show who has an account and how much", async () => {
    render(await AccountsContent());

    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(
      "Accounts",
    );
    const [first, second, third] = within(
      screen.getByRole("list", { name: "Accounts" }),
    ).getAllByRole("listitem");
    expect(first).toHaveTextContent(/^aliceYouAdminSince 2031-02-030 lineups/);
    expect(second).toHaveTextContent(
      /^bobbySince 2031-02-03, invited by alice1 lineup, 2 sets and 0 strats/,
    );
    expect(third).toHaveTextContent(/^carolBlocked/);
  });

  it("are one of the marked sections", async () => {
    render(await AccountsContent());

    expect(
      within(screen.getByRole("navigation", { name: "Admin" }))
        .getAllByRole("link")
        .map((link) => [
          link.getAttribute("href"),
          link.getAttribute("aria-current"),
        ]),
    ).toEqual([
      ["/admin", "page"],
      ["/admin/invitations", null],
      ["/admin/demos", null],
      ["/admin/content", null],
    ]);
  });

  it("get a link for a new password", async () => {
    api.POST.mockResolvedValue({ data: { token: "secret" }, ...ok });
    render(await AccountsContent());
    await click("Reset the password of bobby");

    expect(
      await screen.findByLabelText("Link for a new password of bobby"),
    ).toHaveValue("http://localhost:3000/reset-password#secret");
    expect(api.POST).toHaveBeenCalledWith("/admin/users/{id}/password-reset", {
      params: { path: { id: "2" } },
    });
  });

  it("say why there is no link", async () => {
    api.POST.mockResolvedValue(refused("not_found", "gone"));
    render(await AccountsContent());
    await click("Reset the password of bobby");

    expect(await screen.findByRole("alert")).toHaveTextContent("gone");
  });

  it.each([
    ["Make bobby an admin", "Make admin", "2", { admin: true }],
    ["Remove alice as admin", "Remove admin", "1", { admin: false }],
    ["Block bobby", "Block", "2", { blocked: true }],
    ["Unblock carol", "Unblock", "3", { blocked: false }],
  ])("change after a confirmation: %s", async (trigger, action, id, body) => {
    render(await AccountsContent());
    await click(trigger);
    expect(api.PATCH).not.toHaveBeenCalled();
    await userEvent.click(
      within(dialog()).getByRole("button", { name: action }),
    );

    expect(api.PATCH).toHaveBeenCalledWith("/admin/users/{id}", {
      params: { path: { id } },
      body,
    });
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });

  it("get another name", async () => {
    api.PATCH.mockResolvedValueOnce(refused("username_taken", "taken"));
    render(await AccountsContent());
    await click("Rename bobby");
    const input = screen.getByLabelText("New name");
    expect(input).toHaveValue("bobby");
    await userEvent.clear(input);
    await userEvent.type(input, "alice");
    await click("Rename");
    expect(await screen.findByRole("alert")).toHaveTextContent("taken");
    expect(refresh).not.toHaveBeenCalled();

    await userEvent.clear(input);
    expect(screen.queryByRole("alert")).toBeNull();
    await userEvent.type(input, "robert{Enter}");

    await waitFor(() => expect(refresh).toHaveBeenCalled());
    expect(api.PATCH).toHaveBeenLastCalledWith("/admin/users/{id}", {
      params: { path: { id: "2" } },
      body: { username: "robert" },
    });
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });
});

describe("deleting an account", () => {
  const choice = () => screen.getByLabelText("Lineups, sets and strats");
  const confirm = () => click("Delete account");
  const deletion = (id: string, query: object) => [
    "/admin/users/{id}",
    { params: { path: { id }, query } },
  ];

  it("transfers the content to the admin at first", async () => {
    render(await AccountsContent());
    await click("Delete bobby");
    expect(dialog()).toHaveTextContent("It has 1 lineup, 2 sets and 0 strats.");
    expect(choice()).toHaveDisplayValue("Transfer to alice");
    await confirm();

    expect(api.DELETE).toHaveBeenCalledWith(
      ...deletion("2", { content: "transfer", recipient: "1" }),
    );
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });

  it("can transfer it to somebody else", async () => {
    render(await AccountsContent());
    await click("Delete bobby");
    await userEvent.selectOptions(choice(), "Transfer to carol");
    await confirm();

    expect(api.DELETE).toHaveBeenCalledWith(
      ...deletion("2", { content: "transfer", recipient: "3" }),
    );
  });

  it("can delete it as well", async () => {
    render(await AccountsContent());
    await click("Delete bobby");
    expect(dialog()).not.toHaveTextContent("vanish");
    await userEvent.selectOptions(choice(), "Delete them as well");
    expect(dialog()).toHaveTextContent("vanish from the sets and strats");
    await confirm();

    expect(api.DELETE).toHaveBeenCalledWith(
      ...deletion("2", { content: "delete" }),
    );
  });

  it("transfers the content of the admin to somebody else", async () => {
    render(await AccountsContent());
    await click("Delete alice");

    expect(choice()).toHaveDisplayValue("Transfer to bobby");
  });

  it("forgets a recipient who is gone", async () => {
    const { rerender } = render(
      <AccountList me="1" accounts={[alice, bobby, carol]} />,
    );
    await click("Delete bobby");
    await userEvent.selectOptions(choice(), "Transfer to carol");
    rerender(<AccountList me="1" accounts={[alice, bobby]} />);

    expect(choice()).toHaveDisplayValue("Transfer to alice");
  });
});

describe("the invitations", () => {
  const invitation = (id: string, values: object) => ({
    id,
    createdAt: "2031-02-03T04:05:06Z",
    expiresAt: "2031-02-10T04:05:06Z",
    ...values,
  });

  it("show what became of them", async () => {
    queries.getInvitations.mockResolvedValue([
      invitation("1", { status: "open", createdBy: "alice" }),
      invitation("2", { status: "used", createdBy: "bobby", usedBy: "carol" }),
      invitation("3", { status: "used" }),
      invitation("4", { status: "expired", createdBy: "carol" }),
    ]);
    render(await InvitationsContent());

    expect(
      within(screen.getByRole("list", { name: "Invitations" }))
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "From alice, 2031-02-03OpenExpires on 2031-02-10Revoke",
      "From bobby, 2031-02-03RedeemedRedeemed by carol",
      "Without a creator, 2031-02-03RedeemedRedeemed by a deleted account",
      "From carol, 2031-02-03ExpiredExpired on 2031-02-10",
    ]);
  });

  it("can be revoked while they are open", async () => {
    queries.getInvitations.mockResolvedValue([
      invitation("1", { status: "open", createdBy: "alice" }),
    ]);
    render(await InvitationsContent());
    await click("Revoke the invitation: From alice, 2031-02-03");
    expect(api.DELETE).not.toHaveBeenCalled();
    await click("Revoke");

    expect(api.DELETE).toHaveBeenCalledWith("/admin/invitations/{id}", {
      params: { path: { id: "1" } },
    });
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });

  it("can be none", async () => {
    render(await InvitationsContent());

    expect(
      screen.getByText("There are no invitations yet."),
    ).toBeInTheDocument();
  });
});

describe("the demos and the storage", () => {
  it("show how much storage is taken", async () => {
    render(await AllDemosContent());

    expect(
      ["Screenshots", "Unfinished demos", "Database"].map(
        (term) => screen.getByText(term).nextElementSibling?.textContent,
      ),
    ).toEqual(["2 MB", "0 MB", "9 MB"]);
    expect(screen.getByText("There are no demos.")).toBeInTheDocument();
  });

  it("say when the screenshots cannot be measured", async () => {
    queries.getStorage.mockResolvedValue({ demos: 0, database: 9_000_000 });
    render(await AllDemosContent());

    expect(
      screen.getByText("Screenshots").nextElementSibling,
    ).toHaveTextContent("Not available");
    expect(screen.getByText("Database").nextElementSibling).toHaveTextContent(
      "9 MB",
    );
  });

  it("list the demos of everybody, which can be deleted", async () => {
    const demo = {
      id: "7",
      owner: "bobby",
      fileName: "match.dem",
      size: 250_000_000,
      status: "done",
      createdAt: "2031-02-03T04:05:06Z",
    };
    queries.getAllDemos.mockResolvedValue([
      demo,
      {
        ...demo,
        id: "8",
        fileName: "other.dem",
        status: "failed",
        problem: "damaged",
      },
    ]);
    render(await AllDemosContent());

    expect(row("match.dem").getByText(/bobby/)).toHaveTextContent(
      "bobby · 250 MB · 2031-02-03",
    );
    expect(row("match.dem").getByText("Done")).toBeInTheDocument();
    expect(row("other.dem").getByText(/is damaged/)).toBeInTheDocument();

    await click("Delete match.dem of bobby");
    await click("Delete");
    expect(api.DELETE).toHaveBeenCalledWith("/admin/demos/{id}", {
      params: { path: { id: "7" } },
    });
  });
});

describe("the maps and tags", () => {
  it.each([
    ["Nuke", "Active", "Deactivate", "1", false],
    ["Train", "Inactive", "Activate", "2", true],
  ])("switches %s", async (name, status, action, id, active) => {
    render(await MapsAndTagsContent());
    expect(row(name).getByText(status)).toBeInTheDocument();
    await click(`${action} ${name}`);
    expect(api.PUT).not.toHaveBeenCalled();
    await click(action);

    expect(api.PUT).toHaveBeenCalledWith("/admin/maps/{id}", {
      params: { path: { id } },
      body: { active },
    });
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });

  it("can have no tags", async () => {
    render(await MapsAndTagsContent());

    expect(screen.getByText("There are no tags yet.")).toBeInTheDocument();
  });

  it("deletes a tag", async () => {
    queries.getAllTags.mockResolvedValue([
      { id: "5", name: "exec", lineups: 1 },
      { id: "6", name: "rush", lineups: 2 },
    ]);
    render(await MapsAndTagsContent());
    expect(row("rush").getByText("2 lineups")).toBeInTheDocument();
    await click("Delete exec");
    expect(dialog()).toHaveTextContent("taken away from 1 lineup.");
    await click("Delete");

    expect(api.DELETE).toHaveBeenCalledWith("/admin/tags/{id}", {
      params: { path: { id: "5" } },
    });
  });

  it("merges two tags only after a confirmation", async () => {
    queries.getAllTags.mockResolvedValue([
      { id: "5", name: "exec", lineups: 1 },
    ]);
    api.PUT.mockResolvedValue(refused("tag_exists", "exists"));
    render(await MapsAndTagsContent());
    await click("Rename exec");
    const input = screen.getByLabelText("New name");
    const type = async (name: string) => {
      await userEvent.clear(input);
      await userEvent.type(input, name);
    };
    await type("rush");
    await click("Rename");
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "“exec” is gone",
    );

    // Another name is another question.
    await type("execute");
    expect(screen.queryByRole("button", { name: "Merge" })).toBeNull();
    await click("Rename");
    api.PUT.mockResolvedValue(ok);
    await userEvent.click(await screen.findByRole("button", { name: "Merge" }));

    const call = (name: string, merge: boolean) => [
      "/admin/tags/{id}",
      { params: { path: { id: "5" } }, body: { name, merge } },
    ];
    expect(api.PUT.mock.calls).toEqual([
      call("rush", false),
      call("execute", false),
      call("execute", true),
    ]);
    await waitFor(() => expect(refresh).toHaveBeenCalled());
  });
});
