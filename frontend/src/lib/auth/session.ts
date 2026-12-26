import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { createApiClient } from "@/lib/api/client";
import { SESSION_COOKIE } from "./constants";

/** Where the Go backend can be reached from the Next.js server (not the browser). */
function backendUrl() {
  return process.env.BACKEND_URL ?? "http://localhost:8080";
}

function connect(token: string, fetchImpl?: typeof fetch) {
  return {
    client: createApiClient({ baseUrl: backendUrl(), fetch: fetchImpl }),
    headers: { cookie: `${SESSION_COOKIE}=${token}` },
  };
}

/**
 * An API client for the backend that sends the session of the visitor along, or
 * sends the visitor to the login page when there is no session cookie. It reads
 * cookies, so callers must render inside a <Suspense> boundary.
 */
export async function authenticatedClient(fetchImpl?: typeof fetch) {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) {
    redirect("/login");
  }
  return connect(token, fetchImpl);
}

/**
 * The logged-in user, or undefined. For what is next to a page and must not decide where
 * the visitor goes: a shared page sends them to the login with a way back. Reads cookies,
 * too.
 */
export async function findCurrentUser(fetchImpl?: typeof fetch) {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) {
    return undefined;
  }
  const { client, headers } = connect(token, fetchImpl);
  return (await client.GET("/auth/me", { headers })).data;
}

/**
 * Returns the logged-in user, or sends the visitor to the login page.
 * This is the authoritative check; the proxy only does a quick cookie check.
 */
export async function getCurrentUser(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/auth/me", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}
