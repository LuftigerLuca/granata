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

import { getSharedLineup, getSharedSet, getShareToken } from "./queries";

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

describe("getShareToken", () => {
  it.each(["lineups", "sets"] as const)(
    "returns the token of the visitor's %s",
    async (kind) => {
      const { fetchImpl, requests } = backend({ token: "abc" });

      await expect(getShareToken(kind, "1", fetchImpl)).resolves.toBe("abc");

      expect(requests[0].url).toBe(`http://localhost:8080/${kind}/1/share`);
      expect(requests[0].headers.get("cookie")).toBe(
        "granata_session=secret-token",
      );
    },
  );

  it("is undefined for something private", async () => {
    await expect(
      getShareToken("sets", "1", backend({}).fetchImpl),
    ).resolves.toBeUndefined();
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getShareToken("sets", "1", backend(problem, 401).fetchImpl),
    ).rejects.toThrow(/^NEXT_REDIRECT \/login$/);
  });
});

describe.each([
  ["lineups", getSharedLineup],
  ["sets", getSharedSet],
] as const)("shared %s", (kind, read) => {
  it("are read with the token", async () => {
    const { fetchImpl, requests } = backend({ owner: "alice" });

    await expect(read("abc", fetchImpl)).resolves.toEqual({ owner: "alice" });

    expect(requests[0].url).toBe(`http://localhost:8080/shared/${kind}/abc`);
  });

  it.each([404, 400])(
    "are the not found page when the backend answers %i",
    async (status) => {
      await expect(
        read("abc", backend(problem, status).fetchImpl),
      ).rejects.toThrow("NEXT_NOT_FOUND");
    },
  );

  it("can be opened again after the login", async () => {
    await expect(read("abc", backend(problem, 401).fetchImpl)).rejects.toThrow(
      `NEXT_REDIRECT /login?next=%2Fshared%2F${kind}%2Fabc`,
    );
  });
});
