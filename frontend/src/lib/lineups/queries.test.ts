import { beforeEach, describe, expect, it, vi } from "vitest";

const cookieStore = { value: undefined as string | undefined };
vi.mock("next/headers", () => ({
  cookies: async () => ({
    get: (name: string) =>
      name === "granata_session" && cookieStore.value !== undefined
        ? { value: cookieStore.value }
        : undefined,
  }),
}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
}));

import { getLineup, getLineups } from "./queries";

const lineup = { id: "1", title: "Window smoke" };

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function asFetch(mock: ReturnType<typeof vi.fn>) {
  return mock as unknown as typeof fetch;
}

const requestOf = (mock: ReturnType<typeof vi.fn>) =>
  (mock.mock.calls[0] as unknown as [Request])[0];

beforeEach(() => {
  cookieStore.value = "secret-token";
});

const unauthenticated = () =>
  jsonResponse(
    { code: "unauthenticated", message: "You are not logged in." },
    401,
  );

describe("getLineups", () => {
  it("returns the lineups and sends the session along", async () => {
    const fetchMock = vi.fn(async () => jsonResponse([lineup]));

    await expect(getLineups(asFetch(fetchMock))).resolves.toEqual([lineup]);

    expect(requestOf(fetchMock).url).toBe("http://localhost:8080/lineups");
    expect(requestOf(fetchMock).headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getLineups(asFetch(vi.fn(async () => unauthenticated()))),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});

describe("getLineup", () => {
  it("returns the lineup of the id", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(lineup));

    await expect(getLineup("1", asFetch(fetchMock))).resolves.toEqual(lineup);

    expect(requestOf(fetchMock).url).toBe("http://localhost:8080/lineups/1");
  });

  it.each([404, 400])(
    "shows the not found page when the backend answers %i",
    async (status) => {
      const fetchMock = vi.fn(async () =>
        jsonResponse({ code: "x", message: "x" }, status),
      );

      await expect(getLineup("1", asFetch(fetchMock))).rejects.toThrow(
        "NEXT_NOT_FOUND",
      );
    },
  );

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getLineup("1", asFetch(vi.fn(async () => unauthenticated()))),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});
