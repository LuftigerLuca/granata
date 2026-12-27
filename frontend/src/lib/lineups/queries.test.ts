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

import { NO_FILTERS } from "./filters";
import { getLineup, getLineups, getTags, hasOwnLineups } from "./queries";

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
    const fetchMock = vi.fn(async () =>
      jsonResponse({ items: [lineup], hasMore: false }),
    );

    await expect(
      getLineups("nuke", NO_FILTERS, asFetch(fetchMock)),
    ).resolves.toEqual([lineup]);

    expect(requestOf(fetchMock).url).toBe(
      "http://localhost:8080/lineups?map=nuke&limit=200&offset=0",
    );
    expect(requestOf(fetchMock).headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("passes the filters on and reads all pages", async () => {
    const second = { id: "2", title: "Short flash" };
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ items: [lineup], hasMore: true }))
      .mockResolvedValueOnce(jsonResponse({ items: [second], hasMore: false }));

    await expect(
      getLineups(
        "mirage",
        {
          types: ["smoke", "he"],
          side: "t",
          tags: ["a", "b c"],
          q: "x&y",
          mine: true,
          favorites: true,
        },
        asFetch(fetchMock),
      ),
    ).resolves.toEqual([lineup, second]);

    const queries = fetchMock.mock.calls.map(
      ([request]) => new URL((request as Request).url).searchParams,
    );
    expect(queries.map((query) => query.get("offset"))).toEqual(["0", "1"]);
    for (const query of queries) {
      expect(query.getAll("grenadeType")).toEqual(["smoke", "he"]);
      expect(query.get("side")).toBe("t");
      expect(query.getAll("tag")).toEqual(["a", "b c"]);
      expect(query.get("q")).toBe("x&y");
      expect(query.get("mine")).toBe("true");
      expect(query.get("favorite")).toBe("true");
    }
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getLineups(
        "nuke",
        NO_FILTERS,
        asFetch(vi.fn(async () => unauthenticated())),
      ),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});

describe("getTags", () => {
  it("returns the tags of the lineups on the map", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(["mid", "retake"]));

    await expect(getTags("nuke", asFetch(fetchMock))).resolves.toEqual([
      "mid",
      "retake",
    ]);

    expect(requestOf(fetchMock).url).toBe(
      "http://localhost:8080/tags?map=nuke",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      getTags("nuke", asFetch(vi.fn(async () => unauthenticated()))),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });
});

describe("hasOwnLineups", () => {
  it.each([
    [[lineup], true],
    [[], false],
  ])("asks for one lineup of the visitor (%#)", async (items, expected) => {
    const fetchMock = vi.fn(async () => jsonResponse({ items, hasMore: true }));

    await expect(hasOwnLineups(asFetch(fetchMock))).resolves.toBe(expected);

    expect(requestOf(fetchMock).url).toBe(
      "http://localhost:8080/lineups?mine=true&limit=1",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(
      hasOwnLineups(asFetch(vi.fn(async () => unauthenticated()))),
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
