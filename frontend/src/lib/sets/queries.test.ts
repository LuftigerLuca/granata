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

import { getSet, getSets } from "./queries";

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

describe("getSets", () => {
  it("returns the sets and sends the session along", async () => {
    const { fetchImpl, requests } = backend([{ id: "1" }]);

    await expect(getSets(fetchImpl)).resolves.toEqual([{ id: "1" }]);

    expect(requests[0].url).toBe("http://localhost:8080/sets");
    expect(requests[0].headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getSets(backend(problem, 401).fetchImpl)).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});

describe("getSet", () => {
  it("returns the set of the id", async () => {
    const { fetchImpl, requests } = backend({ set: { id: "1" }, lineups: [] });

    await expect(getSet("1", fetchImpl)).resolves.toEqual({
      set: { id: "1" },
      lineups: [],
    });

    expect(requests[0].url).toBe("http://localhost:8080/sets/1");
  });

  it.each([404, 400])(
    "shows the not found page when the backend answers %i",
    async (status) => {
      await expect(
        getSet("1", backend(problem, status).fetchImpl),
      ).rejects.toThrow("NEXT_NOT_FOUND");
    },
  );

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getSet("1", backend(problem, 401).fetchImpl)).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});
