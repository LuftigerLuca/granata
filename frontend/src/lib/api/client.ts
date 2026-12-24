import createClient from "openapi-fetch";
import type { paths } from "./schema";

interface ApiClientOptions {
  /** Defaults to the `/api` proxy of the Next.js server (see next.config.ts). */
  baseUrl?: string;
  fetch?: typeof fetch;
}

/**
 * Creates the typed API client. The browser talks to the Next.js origin, which
 * proxies `/api/*` to the Go backend, so the session cookie stays same-origin.
 */
export function createApiClient({
  baseUrl = "/api",
  fetch,
}: ApiClientOptions = {}) {
  return createClient<paths>({ baseUrl, fetch });
}
