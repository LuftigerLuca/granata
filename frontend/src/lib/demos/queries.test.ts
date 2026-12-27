import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
}));

import {
  getDemoRound,
  getDemos,
  getDemoWithRounds,
  getDemoWithThrows,
} from "./queries";

const answer = (body: unknown, status: number) =>
  vi.fn<typeof fetch>(
    async () =>
      new Response(JSON.stringify(body), {
        status,
        headers: { "Content-Type": "application/json" },
      }),
  );

describe("getDemos", () => {
  it("returns the demos and sends the session along", async () => {
    const demos = [{ id: "1", fileName: "match.dem" }];
    const fetchMock = answer(demos, 200);

    await expect(getDemos(fetchMock)).resolves.toEqual(demos);

    const request = fetchMock.mock.calls[0][0] as Request;
    expect(request.url).toBe("http://localhost:8080/demos");
    expect(request.headers.get("cookie")).toBe("granata_session=secret-token");
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getDemos(answer({}, 401))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});

describe.each([
  { get: getDemoWithThrows, part: "throws" },
  { get: getDemoWithRounds, part: "rounds" },
])("the demo with its $part", ({ get, part }) => {
  it("returns the demo and what is in it", async () => {
    const fetchMock = vi.fn<typeof fetch>(async (input) => {
      const { url } = input as Request;
      return Response.json(
        url.endsWith(`/${part}`) ? [{ id: "t" }] : { id: "7" },
      );
    });

    await expect(get("7", fetchMock)).resolves.toEqual({
      demo: { id: "7" },
      [part]: [{ id: "t" }],
    });
  });

  it.each([404, 400])("answers %i with the 404 page", async (status) => {
    await expect(get("7", answer({}, status))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(get("7", answer({}, 401))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });

  it("does the same when the session ends between the two requests", async () => {
    const fetchMock = vi.fn<typeof fetch>(async (input) =>
      (input as Request).url.endsWith(`/${part}`)
        ? Response.json({}, { status: 401 })
        : Response.json({ id: "7" }),
    );
    await expect(get("7", fetchMock)).rejects.toThrow("NEXT_REDIRECT /login");
  });
});

describe("getDemoRound", () => {
  it("returns the round", async () => {
    const fetchMock = answer({ players: [] }, 200);

    await expect(getDemoRound("7", 3, fetchMock)).resolves.toEqual({
      players: [],
    });
    const request = fetchMock.mock.calls[0][0] as Request;
    expect(request.url).toBe("http://localhost:8080/demos/7/rounds/3");
  });

  it("answers an unknown round with the 404 page", async () => {
    await expect(getDemoRound("7", 3, answer({}, 404))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getDemoRound("7", 3, answer({}, 401))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});
