import { createApiClient } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";

export type Demo = components["schemas"]["Demo"];

// The same limits as the backend (internal/demos); the backend stays the authority.
const MAX_BYTES = 600_000_000;
const PART_BYTES = 8_000_000;

/** How long to wait before each new try of a part, in milliseconds. */
const RETRY_DELAYS = [1000, 3000, 9000];

/** Why a file cannot be uploaded, or null. Spares the user an upload that would be refused. */
export function demoProblem({ name, size }: { name: string; size: number }) {
  if (!name.toLowerCase().endsWith(".dem")) {
    return "Choose a .dem file. Unpack a compressed demo (.gz, .bz2, .zst) first.";
  }
  if (size > MAX_BYTES) {
    return "Choose a demo of at most 600 MB.";
  }
  return null;
}

interface UploadOptions {
  /** Called when the upload has started and after every part. */
  onProgress: (demo: Demo) => void;
  /** Cancels the upload. */
  signal: AbortSignal;
}

export type UploadResult =
  | { status: "uploaded"; demo: Demo }
  | { status: "cancelled" }
  | { status: "failed"; message: string };

/**
 * Uploads a demo in parts, because Next.js lets only 10 MB through in one request.
 * A part that fails is tried again, so a short network failure does not end the upload.
 * A cancelled or failed upload is deleted.
 */
export async function uploadDemo(
  file: File,
  { onProgress, signal }: UploadOptions,
): Promise<UploadResult> {
  const client = createApiClient();
  const created = await attempt(() =>
    client.POST("/demos", { body: { fileName: file.name, size: file.size } }),
  );
  if (!created.data) {
    return { status: "failed", message: created.message };
  }

  let demo = created.data;
  const params = { path: { id: demo.id } };
  const discard = () => attempt(() => client.DELETE("/demos/{id}", { params }));
  let failures = 0;
  while (demo.status === "uploading") {
    onProgress(demo);
    const offset = demo.received;
    const sent = await attempt(() =>
      client.PUT("/demos/{id}/parts", {
        params: { ...params, query: { offset } },
        // The body is the part itself; the generated type of a binary body is string.
        body: file.slice(offset, offset + PART_BYTES) as unknown as string,
        bodySerializer: (body) => body,
        headers: { "Content-Type": "application/octet-stream" },
        signal,
      }),
    );
    if (signal.aborted) {
      await discard();
      return { status: "cancelled" };
    }
    if (sent.data) {
      demo = sent.data;
      failures = 0;
      continue;
    }
    if (!sent.temporary || failures === RETRY_DELAYS.length) {
      await discard();
      return { status: "failed", message: sent.message };
    }
    await sleep(RETRY_DELAYS[failures], signal);
    failures++;
    // The part may have arrived although its answer did not.
    const current = await attempt(() => client.GET("/demos/{id}", { params }));
    demo = current.data ?? demo;
  }
  return { status: "uploaded", demo };
}

interface ApiResult<T> {
  data?: T;
  error?: { message?: string };
  response: Response;
}

/** Runs a request. A failure is temporary when the same request can succeed later. */
async function attempt<T>(request: () => Promise<ApiResult<T>>) {
  try {
    const { data, error, response } = await request();
    return {
      data,
      message: error?.message ?? "Something went wrong.",
      temporary: response.status >= 500 || response.status === 409,
    };
  } catch {
    return { message: "The server is not reachable.", temporary: true };
  }
}

/** Waits, but not longer than until the signal is aborted. */
function sleep(ms: number, signal: AbortSignal) {
  return new Promise<void>((resolve) => {
    const timer = setTimeout(resolve, ms);
    signal.addEventListener(
      "abort",
      () => {
        clearTimeout(timer);
        resolve();
      },
      { once: true },
    );
  });
}
