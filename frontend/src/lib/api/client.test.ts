import { afterEach, describe, expect, it, vi } from "vitest";
import { createApiClient } from "./client";

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function requestOf(fetchMock: ReturnType<typeof vi.fn>): Request {
  return (fetchMock.mock.calls[0] as unknown as [Request])[0];
}

afterEach(() => vi.unstubAllGlobals());

describe("createApiClient", () => {
  it("types the answer of an operation", async () => {
    const fetchMock = vi.fn(async () => jsonResponse({ status: "ok" }));
    const client = createApiClient({
      baseUrl: "http://localhost/api",
      fetch: fetchMock as unknown as typeof fetch,
    });

    const { data, error } = await client.GET("/healthz");

    expect(error).toBeUndefined();
    expect(data?.status).toBe("ok");
    expect(new URL(requestOf(fetchMock).url).pathname).toBe("/api/healthz");
  });

  it("returns the error shape of the contract for a failing dependency", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(
        {
          code: "database_unavailable",
          message: "The database is not reachable.",
        },
        503,
      ),
    );
    const client = createApiClient({
      baseUrl: "http://localhost/api",
      fetch: fetchMock as unknown as typeof fetch,
    });

    const { data, error, response } = await client.GET("/readyz");

    expect(data).toBeUndefined();
    expect(response.status).toBe(503);
    expect(error?.code).toBe("database_unavailable");
  });

  it("defaults to the /api proxy of the current origin", async () => {
    // Browsers resolve relative request URLs against the page; Node does not.
    vi.stubGlobal(
      "Request",
      class OriginRequest extends Request {
        constructor(input: RequestInfo | URL, init?: RequestInit) {
          super(
            typeof input === "string"
              ? new URL(input, "http://localhost:3000")
              : input,
            init,
          );
        }
      },
    );
    const fetchMock = vi.fn(async () => jsonResponse({ status: "ok" }));
    const client = createApiClient({
      fetch: fetchMock as unknown as typeof fetch,
    });

    await client.GET("/healthz");

    expect(new URL(requestOf(fetchMock).url).pathname).toBe("/api/healthz");
  });
});
