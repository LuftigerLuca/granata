import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const put = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post, PUT: put }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));

import { SetForm } from "./set-form";

const set = {
  id: "7",
  map: "mirage",
  name: "A execute",
  description: "Fast.",
  lineupCount: 0,
  editable: true,
  createdAt: "",
  updatedAt: "",
};
const maps = [
  { slug: "mirage", name: "Mirage" },
  { slug: "nuke", name: "Nuke" },
];
const map = () => screen.getByRole("combobox", { name: "Map" });
const name = () => screen.getByLabelText("Name");
const description = () => screen.getByLabelText("Description");
const submit = (label: string) =>
  userEvent.click(screen.getByRole("button", { name: label }));

beforeEach(() => vi.clearAllMocks());

describe("SetForm", () => {
  it("creates a set, opens it and starts over empty", async () => {
    post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });
    render(<SetForm maps={maps} />);

    await userEvent.selectOptions(map(), "Nuke");
    await userEvent.type(name(), " Retake ");
    await userEvent.type(description(), "Slow.");
    await submit("Create set");

    expect(post).toHaveBeenCalledWith("/sets", {
      body: { map: "nuke", name: "Retake", description: "Slow." },
    });
    expect(router.push).toHaveBeenCalledWith("/sets/9");
    expect(router.refresh).toHaveBeenCalled();
    expect(map()).toHaveValue("");
    expect(name()).toHaveValue("");
    expect(description()).toHaveValue("");
  });

  it("changes a set, but not its map", async () => {
    put.mockResolvedValue({ data: set, response: { ok: true } });
    render(<SetForm set={set} />);
    expect(description()).toHaveValue("Fast.");
    expect(screen.queryByRole("combobox")).toBeNull();

    await userEvent.clear(name());
    await userEvent.type(name(), "B execute");
    await submit("Save changes");

    expect(put).toHaveBeenCalledWith("/sets/{id}", {
      params: { path: { id: "7" } },
      body: { name: "B execute", description: "Fast." },
    });
    expect(router.push).toHaveBeenCalledWith("/sets/7");
  });

  it("asks for a map and a name before it sends anything", async () => {
    render(<SetForm maps={maps} />);

    await submit("Create set");

    expect(await screen.findByText("Enter a name.")).toBeInTheDocument();
    expect(screen.getByText("Choose a map.")).toBeInTheDocument();
    expect(map()).toBeInvalid();
    expect(post).not.toHaveBeenCalled();
  });

  it("shows why the backend refuses it", async () => {
    post.mockResolvedValue({
      error: { message: "invalid input" },
      response: { ok: false },
    });
    render(<SetForm maps={maps} />);

    await userEvent.selectOptions(map(), "Mirage");
    await userEvent.type(name(), "X");
    await submit("Create set");

    expect(await screen.findByRole("alert")).toHaveTextContent("invalid input");
    expect(router.push).not.toHaveBeenCalled();
    expect(name()).toHaveValue("X");
  });
});
