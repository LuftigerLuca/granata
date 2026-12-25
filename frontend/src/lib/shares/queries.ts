import { notFound, redirect } from "next/navigation";
import { loginPath } from "@/lib/auth/return-path";
import { authenticatedClient } from "@/lib/auth/session";

/** What can be shared, named like the paths of the API and of the pages. */
export type ShareKind = "lineups" | "sets";

/** The page that a share link opens, which is also its path in the API. */
export function sharedPath(kind: ShareKind, token: string) {
  return `/shared/${kind}/${token}`;
}

/** The data of an answer; anything that cannot be read is a 404, a missing session leads to the login. */
function dataOrLeave<T>(
  { data, response }: { data?: T; response: Response },
  login: string,
) {
  if (response.status === 404 || response.status === 400) {
    notFound();
  }
  if (!data) {
    redirect(login);
  }
  return data;
}

/** The token of the visitor's own lineup or set, or undefined while it is private. */
export async function getShareToken(
  kind: ShareKind,
  id: string,
  fetchImpl?: typeof fetch,
) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const answer = await client.GET(`/${kind}/{id}/share`, {
    params: { path: { id } },
    headers,
  });
  return dataOrLeave(answer, "/login").token;
}

/** A lineup that somebody shared. */
export async function getSharedLineup(token: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const answer = await client.GET("/shared/lineups/{token}", {
    params: { path: { token } },
    headers,
  });
  return dataOrLeave(answer, loginPath(sharedPath("lineups", token)));
}

/** A set that somebody shared, with its lineups in order. */
export async function getSharedSet(token: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const answer = await client.GET("/shared/sets/{token}", {
    params: { path: { token } },
    headers,
  });
  return dataOrLeave(answer, loginPath(sharedPath("sets", token)));
}
