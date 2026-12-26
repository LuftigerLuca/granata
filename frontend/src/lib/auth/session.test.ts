import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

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
}));

import { findCurrentUser, getCurrentUser } from "./session";

const alice = { id: "11111111-1111-1111-1111-111111111111", username: "alice" };

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

beforeEach(() => {
  cookieStore.value = undefined;
});
afterEach(() => vi.unstubAllEnvs());

describe("getCurrentUser", () => {
  it("sends visitors without a session cookie to the login page", async () => {
    const fetchMock = vi.fn();

    await expect(
      getCurrentUser(fetchMock as unknown as typeof fetch),
    ).rejects.toThrow("NEXT_REDIRECT /login");
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("sends visitors with an invalid session to the login page", async () => {
    cookieStore.value = "stale";
    const fetchMock = vi.fn(async () =>
      jsonResponse(
        { code: "unauthenticated", message: "You are not logged in." },
        401,
      ),
    );

    await expect(
      getCurrentUser(fetchMock as unknown as typeof fetch),
    ).rejects.toThrow("NEXT_REDIRECT /login");
  });

  it("returns the user and forwards the session cookie to the backend", async () => {
    cookieStore.value = "secret-token";
    const fetchMock = vi.fn(async () => jsonResponse(alice));

    const user = await getCurrentUser(fetchMock as unknown as typeof fetch);

    expect(user).toEqual(alice);
    const request = (fetchMock.mock.calls[0] as unknown as [Request])[0];
    expect(request.url).toBe("http://localhost:8080/auth/me");
    expect(request.headers.get("cookie")).toBe("granata_session=secret-token");
  });

  it("talks to the backend configured in BACKEND_URL", async () => {
    vi.stubEnv("BACKEND_URL", "http://backend:8080");
    cookieStore.value = "secret-token";
    const fetchMock = vi.fn(async () => jsonResponse(alice));

    await getCurrentUser(fetchMock as unknown as typeof fetch);

    const request = (fetchMock.mock.calls[0] as unknown as [Request])[0];
    expect(request.url).toBe("http://backend:8080/auth/me");
  });
});

describe("findCurrentUser", () => {
  it("returns the user of the session", async () => {
    cookieStore.value = "secret-token";

    await expect(
      findCurrentUser(vi.fn(async () => jsonResponse(alice))),
    ).resolves.toEqual(alice);
  });

  it("returns nothing without a valid session, and does not redirect", async () => {
    const fetchMock = vi.fn(async () => jsonResponse({}, 401));
    await expect(findCurrentUser(fetchMock)).resolves.toBeUndefined();
    expect(fetchMock).not.toHaveBeenCalled();

    cookieStore.value = "stale";
    await expect(findCurrentUser(fetchMock)).resolves.toBeUndefined();
  });
});
