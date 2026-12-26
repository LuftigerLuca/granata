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
  name: "A execute",
  description: "Fast.",
  lineupCount: 0,
  editable: true,
  createdAt: "",
  updatedAt: "",
};
const name = () => screen.getByLabelText("Name");
const description = () => screen.getByLabelText("Description");
const submit = (label: string) =>
  userEvent.click(screen.getByRole("button", { name: label }));

beforeEach(() => vi.clearAllMocks());

describe("SetForm", () => {
  it("creates a set, opens it and starts over empty", async () => {
    post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });
    render(<SetForm />);

    await userEvent.type(name(), " Retake ");
    await userEvent.type(description(), "Slow.");
    await submit("Create set");

    expect(post).toHaveBeenCalledWith("/sets", {
      body: { name: "Retake", description: "Slow." },
    });
    expect(router.push).toHaveBeenCalledWith("/sets/9");
    expect(router.refresh).toHaveBeenCalled();
    expect(name()).toHaveValue("");
    expect(description()).toHaveValue("");
  });

  it("changes a set", async () => {
    put.mockResolvedValue({ data: set, response: { ok: true } });
    render(<SetForm set={set} />);
    expect(description()).toHaveValue("Fast.");

    await userEvent.clear(name());
    await userEvent.type(name(), "B execute");
    await submit("Save changes");

    expect(put).toHaveBeenCalledWith("/sets/{id}", {
      params: { path: { id: "7" } },
      body: { name: "B execute", description: "Fast." },
    });
    expect(router.push).toHaveBeenCalledWith("/sets/7");
  });

  it("asks for a name before it sends anything", async () => {
    render(<SetForm />);

    await submit("Create set");

    expect(await screen.findByText("Enter a name.")).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("shows why the backend refuses it", async () => {
    post.mockResolvedValue({
      error: { message: "invalid input" },
      response: { ok: false },
    });
    render(<SetForm />);

    await userEvent.type(name(), "X");
    await submit("Create set");

    expect(await screen.findByRole("alert")).toHaveTextContent("invalid input");
    expect(router.push).not.toHaveBeenCalled();
    expect(name()).toHaveValue("X");
  });
});
