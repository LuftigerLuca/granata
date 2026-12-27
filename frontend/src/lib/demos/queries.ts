import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The visitor's uploaded demos, the newest first. */
export async function getDemos(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/demos", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/** One demo of the visitor and its rounds, with the same redirects as getDemoWithThrows. */
export async function getDemoWithRounds(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const options = { params: { path: { id } }, headers };
  const [{ data: demo, response }, { data: rounds }] = await Promise.all([
    client.GET("/demos/{id}", options),
    client.GET("/demos/{id}/rounds", options),
  ]);
  if (response.status === 404 || response.status === 400) {
    notFound();
  }
  if (!demo || !rounds) {
    redirect("/login");
  }
  return { demo, rounds };
}

/** What everybody did in a round of a demo of the visitor. */
export async function getDemoRound(
  id: string,
  number: number,
  fetchImpl?: typeof fetch,
) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/demos/{id}/rounds/{number}", {
    params: { path: { id, number } },
    headers,
  });
  if (response.status === 404) {
    notFound();
  }
  if (!data) {
    redirect("/login");
  }
  return data;
}

/**
 * One demo of the visitor and its throws. An unknown id, a malformed one (400) and
 * another user's demo are a 404, a missing session sends the visitor to the login.
 */
export async function getDemoWithThrows(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const options = { params: { path: { id } }, headers };
  const [{ data: demo, response }, { data: throws }] = await Promise.all([
    client.GET("/demos/{id}", options),
    client.GET("/demos/{id}/throws", options),
  ]);
  if (response.status === 404 || response.status === 400) {
    notFound();
  }
  if (!demo || !throws) {
    redirect("/login");
  }
  return { demo, throws };
}
