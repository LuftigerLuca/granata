import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The lineups of the visitor, the newest first. */
export async function getLineups(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/lineups", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/**
 * One lineup of the visitor. An unknown id, a malformed one (400) and another
 * user's lineup are a 404, a missing session sends the visitor to the login.
 */
export async function getLineup(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/lineups/{id}", {
    params: { path: { id } },
    headers,
  });
  if (response.status === 404 || response.status === 400) {
    notFound();
  }
  if (!data) {
    redirect("/login");
  }
  return data;
}
