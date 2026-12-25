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

import { getTeam, getTeams } from "./queries";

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

describe("getTeams", () => {
  it("returns the teams and sends the session along", async () => {
    const { fetchImpl, requests } = backend([{ id: "1" }]);

    await expect(getTeams(fetchImpl)).resolves.toEqual([{ id: "1" }]);

    expect(requests[0].url).toBe("http://localhost:8080/teams");
    expect(requests[0].headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getTeams(backend(problem, 401).fetchImpl)).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});

describe("getTeam", () => {
  it("returns the team of the id", async () => {
    const { fetchImpl, requests } = backend({ team: { id: "1" }, members: [] });

    await expect(getTeam("1", fetchImpl)).resolves.toEqual({
      team: { id: "1" },
      members: [],
    });

    expect(requests[0].url).toBe("http://localhost:8080/teams/1");
  });

  it.each([404, 400])(
    "shows the not found page when the backend answers %i",
    async (status) => {
      await expect(
        getTeam("1", backend(problem, status).fetchImpl),
      ).rejects.toThrow("NEXT_NOT_FOUND");
    },
  );

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getTeam("1", backend(problem, 401).fetchImpl)).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});
