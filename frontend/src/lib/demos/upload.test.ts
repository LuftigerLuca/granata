import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const put = vi.fn();
const get = vi.fn();
const del = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post, PUT: put, GET: get, DELETE: del }),
}));

import { demoProblem, uploadDemo } from "./upload";

const SIZE = 20_000_000;
const file = new File([new Uint8Array(SIZE)], "match.dem");

/** The demo after so many bytes have arrived. */
const demo = (received: number) => ({
  id: "7",
  fileName: "match.dem",
  size: SIZE,
  received,
  status: received === SIZE ? "waiting" : "uploading",
});
const ok = (data?: unknown) => ({ data, response: { status: 200 } });
const failure = (status: number, message?: string) => ({
  error: { message },
  response: { status },
});
const offsets = () =>
  put.mock.calls.map(([, options]) => options.params.query.offset);

function start() {
  const controller = new AbortController();
  const onProgress = vi.fn();
  const result = uploadDemo(file, { onProgress, signal: controller.signal });
  return { controller, onProgress, result };
}

beforeEach(() => {
  vi.resetAllMocks();
  vi.useFakeTimers();
  post.mockResolvedValue(ok(demo(0)));
  del.mockResolvedValue(ok());
  put.mockImplementation(async (_, { params, body }) =>
    ok(demo(params.query.offset + body.size)),
  );
});
afterEach(() => vi.useRealTimers());

describe("demoProblem", () => {
  it.each([
    ["match.dem", 600_000_000, null],
    ["MATCH.DEM", 1, null],
    ["match.dem.gz", 1, "Unpack a compressed demo"],
    ["match.dem", 600_000_001, "at most 600 MB"],
  ])("%s with %i bytes", (name, size, problem) => {
    const got = demoProblem({ name, size });
    if (problem) {
      expect(got).toContain(problem);
    } else {
      expect(got).toBeNull();
    }
  });
});

describe("uploadDemo", () => {
  it("sends the file in parts of 8 MB and reports the progress", async () => {
    const { onProgress, result } = start();

    await expect(result).resolves.toEqual({
      status: "uploaded",
      demo: demo(SIZE),
    });
    expect(post).toHaveBeenCalledWith("/demos", {
      body: { fileName: "match.dem", size: SIZE },
    });
    expect(offsets()).toEqual([0, 8_000_000, 16_000_000]);
    expect(onProgress.mock.calls.map(([{ received }]) => received)).toEqual([
      0, 8_000_000, 16_000_000,
    ]);
    const [path, options] = put.mock.calls[2];
    expect(path).toBe("/demos/{id}/parts");
    expect(options.params.path).toEqual({ id: "7" });
    expect(options.headers).toEqual({
      "Content-Type": "application/octet-stream",
    });
    expect(options.bodySerializer(options.body).size).toBe(4_000_000);
    expect(del).not.toHaveBeenCalled();
  });

  it("does not start when the backend refuses the demo", async () => {
    post.mockResolvedValue(failure(409, "at most 3 demos"));

    await expect(start().result).resolves.toEqual({
      status: "failed",
      message: "at most 3 demos",
    });
    expect(put).not.toHaveBeenCalled();
    expect(del).not.toHaveBeenCalled();
  });

  it("goes on where the backend is after a failure", async () => {
    // The first part arrives, but its answer gets lost.
    put.mockRejectedValueOnce(new TypeError("network"));
    get.mockResolvedValueOnce(ok(demo(8_000_000)));
    // The second one fails, and so does the question where to go on.
    put.mockResolvedValueOnce(failure(500));
    get.mockRejectedValueOnce(new TypeError("network"));

    const { result } = start();
    await vi.runAllTimersAsync();

    await expect(result).resolves.toMatchObject({ status: "uploaded" });
    expect(offsets()).toEqual([0, 8_000_000, 8_000_000, 16_000_000]);
  });

  it("gives up after three more tries and deletes the demo", async () => {
    put.mockResolvedValue(failure(502));
    get.mockResolvedValue(ok(demo(0)));

    const { result } = start();
    await vi.runAllTimersAsync();

    await expect(result).resolves.toEqual({
      status: "failed",
      message: "Something went wrong.",
    });
    expect(put).toHaveBeenCalledTimes(4);
    expect(del).toHaveBeenCalledWith("/demos/{id}", {
      params: { path: { id: "7" } },
    });
  });

  it("does not repeat a part that the backend refuses", async () => {
    put.mockResolvedValue(failure(415, "the file is not a CS2 demo"));

    await expect(start().result).resolves.toEqual({
      status: "failed",
      message: "the file is not a CS2 demo",
    });
    expect(put).toHaveBeenCalledTimes(1);
  });

  it("deletes the demo when the upload is cancelled", async () => {
    const { controller, result } = start();
    put.mockImplementation(async () => {
      controller.abort();
      throw new DOMException("aborted", "AbortError");
    });

    await expect(result).resolves.toEqual({ status: "cancelled" });
    expect(del).toHaveBeenCalledTimes(1);
  });

  it("does not wait for the next try when it is cancelled", async () => {
    put.mockRejectedValue(new TypeError("network"));
    get.mockResolvedValue(ok(demo(0)));
    const { controller, result } = start();
    await vi.advanceTimersByTimeAsync(10);

    controller.abort();

    await expect(result).resolves.toEqual({ status: "cancelled" });
  });
});
