import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
}));

import { getProgressSummary } from "./queries";

const answer = (body: unknown, status: number) =>
  vi.fn<typeof fetch>(
    async () =>
      new Response(JSON.stringify(body), {
        status,
        headers: { "Content-Type": "application/json" },
      }),
  );

describe("getProgressSummary", () => {
  it("returns the counts and sends the session along", async () => {
    const counts = [{ map: "nuke", grenadeType: "smoke", new: 1 }];
    const fetchMock = answer(counts, 200);

    await expect(getProgressSummary(fetchMock)).resolves.toEqual(counts);

    const request = fetchMock.mock.calls[0][0] as Request;
    expect(request.url).toBe("http://localhost:8080/progress");
    expect(request.headers.get("cookie")).toBe("granata_session=secret-token");
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(getProgressSummary(answer({}, 401))).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});
