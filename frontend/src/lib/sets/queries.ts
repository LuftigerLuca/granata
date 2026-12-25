import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The sets of the visitor, the newest first. */
export async function getSets(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/sets", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/**
 * One set of the visitor with its lineups in order. An unknown id, a malformed one
 * (400) and another user's set are a 404, a missing session sends the visitor to
 * the login.
 */
export async function getSet(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/sets/{id}", {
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
