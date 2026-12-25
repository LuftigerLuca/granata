import { createHash } from "node:crypto";

export interface RadarFile {
  /** File name in the output directory, e.g. `nuke_lower.png`. */
  name: string;
  /** Path of the file in the source repository. */
  source: string;
  /** SHA-256 of the expected content (hex). */
  sha256: string;
}

export interface RadarManifest {
  /** GitHub repository, `owner/name`. */
  repository: string;
  /** The commit the files are loaded from, so the result never changes silently. */
  commit: string;
  files: RadarFile[];
}

export interface FetchDeps {
  fetch: typeof fetch;
  /** The content of a file, or undefined if it does not exist. */
  readFile(path: string): Promise<Uint8Array | undefined>;
  writeFile(path: string, data: Uint8Array): Promise<void>;
  /** Resolves after this many milliseconds. */
  wait(ms: number): Promise<unknown>;
}

export interface FetchResult {
  downloaded: string[];
  unchanged: string[];
}

export function sha256(data: Uint8Array): string {
  return createHash("sha256").update(data).digest("hex");
}

/** The pauses before the second, third and fourth attempt of a download. */
const RETRY_DELAYS = [1000, 3000, 9000];

/** An answer that a later attempt will not change. */
class RefusedError extends Error {}

async function download(url: string, deps: FetchDeps): Promise<Uint8Array> {
  const response = await deps.fetch(url);
  if (!response.ok) {
    const message = `Downloading ${url} failed: HTTP ${response.status}`;
    const passing = response.status >= 500 || response.status === 429;
    throw passing ? new Error(message) : new RefusedError(message);
  }
  return new Uint8Array(await response.arrayBuffer());
}

/** Downloads a file and tries again after a problem that may pass, like a 503 or a lost connection. */
async function downloadWithRetries(url: string, deps: FetchDeps) {
  for (const delay of RETRY_DELAYS) {
    try {
      return await download(url, deps);
    } catch (error) {
      if (error instanceof RefusedError) {
        throw error;
      }
      await deps.wait(delay);
    }
  }
  return download(url, deps);
}

/**
 * Makes sure every radar image of the manifest is in `outDir` with the expected
 * content. Files that are already there and match are left alone; anything that
 * does not match its checksum is an error and is not written.
 */
export async function fetchRadars(
  manifest: RadarManifest,
  outDir: string,
  deps: FetchDeps,
): Promise<FetchResult> {
  const result: FetchResult = { downloaded: [], unchanged: [] };

  for (const file of manifest.files) {
    const target = `${outDir}/${file.name}`;
    const existing = await deps.readFile(target);
    if (existing && sha256(existing) === file.sha256) {
      result.unchanged.push(file.name);
      continue;
    }

    const url = `https://raw.githubusercontent.com/${manifest.repository}/${manifest.commit}/${file.source}`;
    const data = await downloadWithRetries(url, deps);
    const actual = sha256(data);
    if (actual !== file.sha256) {
      throw new Error(
        `${file.name} has the SHA-256 ${actual}, expected ${file.sha256}`,
      );
    }
    await deps.writeFile(target, data);
    result.downloaded.push(file.name);
  }
  return result;
}
