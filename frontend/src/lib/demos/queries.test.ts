import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
}));

import { getDemos } from "./queries";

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
