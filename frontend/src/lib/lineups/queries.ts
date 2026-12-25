import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";
import type { LineupFilters } from "./filters";
import type { Lineup } from "./schema";

/** The largest page the backend gives out. */
const PAGE_SIZE = 200;
/** The number of lineups in one practice session. */
const SESSION_SIZE = 20;

/**
 * All lineups of the visitor on a map, or on every map, that match the filters, the
 * newest first. The callers show every one of them, so this reads all pages.
 */
export async function getLineups(
  map: string | undefined,
  { types, side, tags, q }: LineupFilters,
  fetchImpl?: typeof fetch,
) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const lineups: Lineup[] = [];
  for (let hasMore = true; hasMore;) {
    const { data } = await client.GET("/lineups", {
      params: {
        query: {
          map,
          grenadeType: types,
          side,
          tag: tags,
          q: q || undefined,
          limit: PAGE_SIZE,
          offset: lineups.length,
        },
      },
      headers,
    });
    if (!data) {
      redirect("/login");
    }
    lineups.push(...data.items);
    hasMore = data.hasMore;
  }
  return lineups;
}

/** The first lineups that the visitor should review today, and whether there are more. */
export async function getDueLineups(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/reviews/due", {
    params: { query: { limit: SESSION_SIZE } },
    headers,
  });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/** The tags of the visitor's lineups on a map in alphabetical order. */
export async function getTags(map: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/tags", {
    params: { query: { map } },
    headers,
  });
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
