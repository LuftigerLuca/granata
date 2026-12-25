import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The teams of the visitor, sorted by name. */
export async function getTeams(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/teams", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/**
 * One team of the visitor with its members. An unknown id, a malformed one (400) and a
 * team without the visitor are a 404, a missing session sends the visitor to the login.
 */
export async function getTeam(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/teams/{id}", {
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
