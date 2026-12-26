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

import { getMap, getMaps, mapName } from "./maps";

const mirage = { id: "1", slug: "mirage", name: "Mirage", layers: [] };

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

describe("getMaps", () => {
  it("returns the maps and sends the session along", async () => {
    const fetchMock = vi.fn(async () => jsonResponse([mirage]));

    await expect(getMaps(asFetch(fetchMock))).resolves.toEqual([mirage]);

    expect(requestOf(fetchMock).url).toBe("http://localhost:8080/maps");
    expect(requestOf(fetchMock).headers.get("cookie")).toBe(
      "granata_session=secret-token",
    );
  });

  it("sends visitors without a session cookie to the login page", async () => {
    cookieStore.value = undefined;
    const fetchMock = vi.fn();

    await expect(getMaps(asFetch(fetchMock))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("sends visitors with an invalid session to the login page", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(
        { code: "unauthenticated", message: "You are not logged in." },
        401,
      ),
    );

    await expect(getMaps(asFetch(fetchMock))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});

describe("getMap", () => {
  it("returns the map of the slug", async () => {
    const fetchMock = vi.fn(async () => jsonResponse(mirage));

    await expect(getMap("mirage", asFetch(fetchMock))).resolves.toEqual(mirage);

    expect(requestOf(fetchMock).url).toBe("http://localhost:8080/maps/mirage");
  });

  it("shows the not found page for an unknown map", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(
        { code: "not_found", message: "There is no map with this name." },
        404,
      ),
    );

    await expect(getMap("atlantis", asFetch(fetchMock))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(
        { code: "unauthenticated", message: "You are not logged in." },
        401,
      ),
    );

    await expect(getMap("mirage", asFetch(fetchMock))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});

describe("mapName", () => {
  it("falls back to the slug for a map that is not active", () => {
    expect(mapName([mirage], "mirage")).toBe("Mirage");
    expect(mapName([mirage], "cache")).toBe("cache");
  });
});
