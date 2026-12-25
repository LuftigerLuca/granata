import { describe, expect, it, vi } from "vitest";
import {
  fetchRadars,
  sha256,
  type FetchDeps,
  type RadarManifest,
} from "./fetch-radars";

const bytes = (text: string) => new TextEncoder().encode(text);

const manifest: RadarManifest = {
  repository: "owner/repo",
  commit: "abc123",
  files: [
    { name: "one.png", source: "images/one.png", sha256: sha256(bytes("one")) },
    { name: "two.png", source: "images/two.png", sha256: sha256(bytes("two")) },
  ],
};

function deps(
  overrides: Partial<FetchDeps> & { disk?: Record<string, string> } = {},
) {
  const disk = new Map(Object.entries(overrides.disk ?? {}));
  const written = new Map<string, Uint8Array>();
  const fetchMock = vi.fn(async (url: string | URL | Request) => {
    const name = String(url).split("/").pop();
    return new Response(name === "one.png" ? "one" : "two");
  });
  const wait = vi.fn(async () => {});
  const result: FetchDeps = {
    fetch: (overrides.fetch ?? fetchMock) as unknown as typeof fetch,
    readFile: async (path) =>
      disk.has(path) ? bytes(disk.get(path) as string) : undefined,
    writeFile: async (path, data) => {
      written.set(path, data);
    },
    wait,
  };
  return { deps: result, written, fetchMock, wait };
}

describe("sha256", () => {
  it("returns the hex digest", () => {
    expect(sha256(bytes("test"))).toBe(
      "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
    );
  });
});

describe("fetchRadars", () => {
  it("downloads missing files from the pinned commit", async () => {
    const { deps: d, written, fetchMock } = deps();

    const result = await fetchRadars(manifest, "/out", d);

    expect(result).toEqual({
      downloaded: ["one.png", "two.png"],
      unchanged: [],
    });
    expect([...written.keys()]).toEqual(["/out/one.png", "/out/two.png"]);
    expect(fetchMock.mock.calls[0][0]).toBe(
      "https://raw.githubusercontent.com/owner/repo/abc123/images/one.png",
    );
  });

  it("leaves files alone that already have the expected content", async () => {
    const { deps: d, fetchMock } = deps({
      disk: { "/out/one.png": "one", "/out/two.png": "two" },
    });

    const result = await fetchRadars(manifest, "/out", d);

    expect(result).toEqual({
      downloaded: [],
      unchanged: ["one.png", "two.png"],
    });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("replaces a file whose content differs", async () => {
    const { deps: d, written } = deps({
      disk: { "/out/one.png": "changed", "/out/two.png": "two" },
    });

    const result = await fetchRadars(manifest, "/out", d);

    expect(result).toEqual({ downloaded: ["one.png"], unchanged: ["two.png"] });
    expect(new TextDecoder().decode(written.get("/out/one.png"))).toBe("one");
  });

  it("tries again after a problem that may pass", async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(new Response("", { status: 503 }))
      .mockResolvedValueOnce(new Response("", { status: 429 }))
      .mockRejectedValueOnce(new TypeError("fetch failed"))
      .mockResolvedValueOnce(new Response("one"))
      .mockResolvedValueOnce(new Response("two"));
    const { deps: d, written, wait } = deps({ fetch });

    await fetchRadars(manifest, "/out", d);

    expect([...written.keys()]).toEqual(["/out/one.png", "/out/two.png"]);
    expect(wait.mock.calls).toEqual([[1000], [3000], [9000]]);
  });

  it("gives up after the fourth attempt", async () => {
    const fetch = vi.fn(async () => new Response("", { status: 503 }));
    const { deps: d, written } = deps({ fetch });

    await expect(fetchRadars(manifest, "/out", d)).rejects.toThrow("HTTP 503");

    expect(fetch).toHaveBeenCalledTimes(4);
    expect(written.size).toBe(0);
  });

  it("fails at once when a download is refused", async () => {
    const { deps: d, wait } = deps({
      fetch: (async () =>
        new Response("nope", { status: 404 })) as unknown as typeof fetch,
    });

    await expect(fetchRadars(manifest, "/out", d)).rejects.toThrow(
      "https://raw.githubusercontent.com/owner/repo/abc123/images/one.png failed: HTTP 404",
    );
    expect(wait).not.toHaveBeenCalled();
  });

  it("rejects content that does not match the checksum and writes nothing", async () => {
    const { deps: d, written } = deps({
      fetch: (async () => new Response("tampered")) as unknown as typeof fetch,
    });

    await expect(fetchRadars(manifest, "/out", d)).rejects.toThrow(
      /one\.png has the SHA-256 .*, expected /,
    );
    expect(written.size).toBe(0);
  });
});
