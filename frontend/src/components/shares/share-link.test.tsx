import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderToString } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";

const put = vi.fn();
const del = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ PUT: put, DELETE: del }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { ShareLink } from "./share-link";

const ok = { ok: true };
const refused = { error: { message: "no luck" }, response: { ok: false } };
const button = (name: string) => screen.getByRole("button", { name });
const link = () => screen.queryByRole("textbox", { name: "Link" });

beforeEach(() => vi.clearAllMocks());

describe("ShareLink", () => {
  it.each([
    ["sets", "This set is private."],
    ["lineups", "This lineup has no link."],
  ] as const)("creates and revokes the link of %s", async (kind, text) => {
    put.mockResolvedValue({ data: { token: "abc" }, response: ok });
    del.mockResolvedValue({ response: ok });
    render(<ShareLink kind={kind} id="7" />);
    const options = { params: { path: { id: "7" } } };

    expect(screen.getByText(text, { exact: false })).toBeInTheDocument();
    expect(link()).toBeNull();
    await userEvent.click(button("Create link"));

    expect(await screen.findByRole("textbox", { name: "Link" })).toHaveValue(
      `${window.location.origin}/shared/${kind}/abc`,
    );
    expect(put).toHaveBeenCalledWith(`/${kind}/{id}/share`, options);
    await userEvent.click(button("Stop sharing"));

    await waitFor(() => expect(link()).toBeNull());
    expect(del).toHaveBeenCalledWith(`/${kind}/{id}/share`, options);
    expect(refresh).toHaveBeenCalledTimes(2);
  });

  it("copies the link", async () => {
    const user = userEvent.setup(); // brings a clipboard
    render(<ShareLink kind="sets" id="7" token="abc" />);

    await user.click(button("Copy: Link"));

    expect(await screen.findByText("The link is copied.")).toBeInTheDocument();
    await expect(navigator.clipboard.readText()).resolves.toBe(
      `${window.location.origin}/shared/sets/abc`,
    );
  });

  it("selects the link, and says so when it cannot be copied", async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(
      new Error("not allowed"),
    );
    render(<ShareLink kind="sets" id="7" token="abc" />);

    await user.click(button("Copy: Link"));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "copy it yourself",
    );
    expect(screen.getByRole("status")).toBeEmptyDOMElement();

    const input = link() as HTMLInputElement;
    await user.click(input);
    expect(input.selectionEnd! - input.selectionStart!).toBe(
      input.value.length,
    );
  });

  it("keeps the link when it cannot be revoked", async () => {
    del.mockResolvedValue(refused);
    render(<ShareLink kind="sets" id="7" token="abc" />);

    await userEvent.click(button("Stop sharing"));

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(link()).toBeInTheDocument();
    expect(refresh).not.toHaveBeenCalled();
  });

  it("says what the team and the link show of a shared set", () => {
    const { unmount } = render(<ShareLink kind="sets" id="7" inTeam />);
    expect(screen.getByText(/Only your team can see it/)).toBeInTheDocument();
    unmount();

    render(<ShareLink kind="sets" id="7" token="abc" inTeam />);
    expect(screen.getByText(/only shows your own lineups/)).toBeInTheDocument();
  });

  it("can be rendered on the server, which does not know the address", () => {
    expect(
      renderToString(<ShareLink kind="sets" id="7" token="abc" />),
    ).toContain('value="/shared/sets/abc"');
  });
});
