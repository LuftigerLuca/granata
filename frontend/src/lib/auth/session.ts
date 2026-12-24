import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { createApiClient } from "@/lib/api/client";
import { SESSION_COOKIE } from "./constants";

/** Where the Go backend can be reached from the Next.js server (not the browser). */
function backendUrl() {
  return process.env.BACKEND_URL ?? "http://localhost:8080";
}

/**
 * Returns the logged-in user, or sends the visitor to the login page.
 * This is the authoritative check; the proxy only does a quick cookie check.
 * It reads cookies, so callers must render it inside a <Suspense> boundary.
 */
export async function getCurrentUser(fetchImpl?: typeof fetch) {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (!token) {
    redirect("/login");
  }

  const client = createApiClient({ baseUrl: backendUrl(), fetch: fetchImpl });
  const { data } = await client.GET("/auth/me", {
    headers: { cookie: `${SESSION_COOKIE}=${token}` },
  });
  if (!data) {
    redirect("/login");
  }
  return data;
}
