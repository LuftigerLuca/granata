import { beforeEach, describe, expect, it, vi } from "vitest";

const put = vi.fn();
vi.mock("@/lib/api/client", () => ({ createApiClient: () => ({ PUT: put }) }));

import { createStratSaver } from "./save";

const draft = {
  name: "A",
  description: "",
  plan: { players: [], phases: [] },
};
const saved = (version: number) => ({
  data: { strat: { version } },
  response: { ok: true, status: 200 },
});

beforeEach(() => put.mockReset());

describe("createStratSaver", () => {
  it("bases every version on the one before", async () => {
    put.mockResolvedValueOnce(saved(4)).mockResolvedValueOnce(saved(5));
    const save = createStratSaver("7", 3);

    expect(await save(draft)).toEqual({ ok: true });
    await save(draft);

    expect(put).toHaveBeenNthCalledWith(1, "/strats/{id}", {
      params: { path: { id: "7" } },
      body: { ...draft, version: 3 },
    });
    expect(put.mock.calls[1][1].body.version).toBe(4);
  });

  it.each([
    [409, true],
    [400, false],
  ])("says why it failed (%i)", async (status, outdated) => {
    put.mockResolvedValue({
      error: { message: "no luck" },
      response: { ok: false, status },
    });
    expect(await createStratSaver("7", 3)(draft)).toEqual({
      ok: false,
      message: "no luck",
      outdated,
    });
  });

  it("does not send a strat without a name", async () => {
    expect(await createStratSaver("7", 3)({ ...draft, name: " " })).toEqual({
      ok: false,
      message: "Enter a name for the strat.",
    });
    expect(put).not.toHaveBeenCalled();
  });
});
