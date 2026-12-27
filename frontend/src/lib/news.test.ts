import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
}));

import { getNews } from "./news";

describe("getNews", () => {
  it("returns the news and sends the session along", async () => {
    const news = { items: [], total: 0 };
    const fetchImpl = vi.fn(async () => Response.json(news));

    await expect(getNews(fetchImpl as typeof fetch)).resolves.toEqual(news);

    const [request] = fetchImpl.mock.calls[0] as unknown as [Request];
    expect(request.url).toBe("http://localhost:8080/news");
    expect(request.headers.get("cookie")).toBe("granata_session=secret-token");
  });

  it("sends visitors with an invalid session to the login page", async () => {
    const fetchImpl = async () =>
      Response.json({ code: "x", message: "x" }, { status: 401 });
    await expect(getNews(fetchImpl as typeof fetch)).rejects.toThrow(
      "NEXT_REDIRECT /login",
    );
  });
});
