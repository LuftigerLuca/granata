import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const router = { push: vi.fn(), refresh: vi.fn() };
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => router }));

import { StratForm } from "./strat-form";

const select = (name: string) => screen.getByRole("combobox", { name });
const name = () => screen.getByLabelText("Name");
const submit = () =>
  userEvent.click(screen.getByRole("button", { name: "Create strat" }));

beforeEach(() => {
  vi.clearAllMocks();
  render(<StratForm maps={[{ slug: "nuke", name: "Nuke" }]} />);
});

describe("StratForm", () => {
  it("creates a strat, opens its editor and starts over empty", async () => {
    post.mockResolvedValue({ data: { id: "9" }, response: { ok: true } });

    await userEvent.selectOptions(select("Map"), "Nuke");
    await userEvent.selectOptions(select("Side"), "CT");
    await userEvent.type(name(), " Ramp ");
    await submit();

    expect(post).toHaveBeenCalledWith("/strats", {
      body: { map: "nuke", side: "ct", name: "Ramp", description: "" },
    });
    expect(router.push).toHaveBeenCalledWith("/strats/9/edit");
    expect(router.refresh).toHaveBeenCalled();
    expect(name()).toHaveValue("");
  });

  it("asks for a map and a name before it sends anything", async () => {
    await submit();

    expect(await screen.findByText("Choose a map.")).toBeInTheDocument();
    expect(name()).toBeInvalid();
    expect(post).not.toHaveBeenCalled();
  });

  it("shows why the backend refuses it", async () => {
    post.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false },
    });
    await userEvent.selectOptions(select("Map"), "Nuke");
    await userEvent.type(name(), "Ramp");
    await submit();

    expect(await screen.findByRole("alert")).toHaveTextContent("no luck");
    expect(router.push).not.toHaveBeenCalled();
  });
});
