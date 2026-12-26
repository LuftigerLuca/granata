import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";
import type { StratFilters } from "./filters";

/** The strats of all users that match the filters, the newest first. */
export async function getStrats(
  filters: StratFilters,
  fetchImpl?: typeof fetch,
) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/strats", {
    params: { query: filters },
    headers,
  });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/**
 * One strat with its plan. An unknown id and a malformed one (400) are a 404, a missing
 * session sends the visitor to the login.
 */
export async function getStrat(id: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/strats/{id}", {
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
