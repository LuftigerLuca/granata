import { describe, expect, it } from "vitest";
import { callApi } from "./call";

const ok = new Response(null, { status: 200 });
const failed = new Response(null, { status: 401 });

describe("callApi", () => {
  it("returns the data of a successful call", async () => {
    const outcome = await callApi(async () => ({
      data: { id: 1 },
      response: ok,
    }));
    expect(outcome).toEqual({ ok: true, data: { id: 1 } });
  });

  it("treats an answer without body as success", async () => {
    const outcome = await callApi(async () => ({ response: ok }));
    expect(outcome).toEqual({ ok: true, data: undefined });
  });

  it("returns the message of an error answer", async () => {
    const outcome = await callApi(async () => ({
      error: {
        code: "invalid_credentials",
        message: "Wrong username or password.",
      },
      response: failed,
    }));
    expect(outcome).toEqual({
      ok: false,
      message: "Wrong username or password.",
      code: "invalid_credentials",
    });
  });

  it("falls back to a generic message when the error has none", async () => {
    const outcome = await callApi(async () => ({ response: failed }));
    expect(outcome).toEqual({ ok: false, message: "Something went wrong." });
  });

  it("reports a network failure", async () => {
    const outcome = await callApi(async () => {
      throw new TypeError("fetch failed");
    });
    expect(outcome).toEqual({
      ok: false,
      message: "The server is not reachable.",
    });
  });
});
