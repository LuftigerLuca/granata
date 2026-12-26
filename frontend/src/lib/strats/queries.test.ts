import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
}));

import { getStrat, getStrats } from "./queries";

/** A backend that gives this answer, and the requests it got. */
function backend(body: unknown, status = 200) {
  const requests: Request[] = [];
  const fetchImpl = (async (request: Request) => {
    requests.push(request);
    return new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  }) as typeof fetch;
  return { fetchImpl, requests };
}

const problem = { code: "x", message: "x" };

describe("getStrats", () => {
  it("returns the matching strats and sends the session along", async () => {
    const { fetchImpl, requests } = backend([{ id: "1" }]);

    await expect(
      getStrats({ map: "nuke", side: "ct" }, fetchImpl),
    ).resolves.toEqual([{ id: "1" }]);

    expect(requests[0].url).toBe(
      "http://localhost:8080/strats?map=nuke&side=ct",
    );
    expect(requests[0].headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getStrats({}, backend(problem, 401).fetchImpl),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});

describe("getStrat", () => {
  it("returns the strat of the id", async () => {
    const { fetchImpl, requests } = backend({ strat: { id: "1" }, plan: {} });

    await expect(getStrat("1", fetchImpl)).resolves.toEqual({
      strat: { id: "1" },
      plan: {},
    });

    expect(requests[0].url).toBe("http://localhost:8080/strats/1");
  });

  it.each([404, 400])(
    "shows the not found page when the backend answers %i",
    async (status) => {
      await expect(
        getStrat("1", backend(problem, status).fetchImpl),
      ).rejects.toThrow("NEXT_NOT_FOUND");
    },
  );

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getStrat("1", backend(problem, 401).fetchImpl),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});
