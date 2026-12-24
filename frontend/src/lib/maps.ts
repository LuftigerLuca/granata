import { notFound, redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The active maps in display order, each with its layers. */
export async function getMaps(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/maps", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}

/** One map with its layers. Unknown maps are a 404, a missing session sends the visitor to the login. */
export async function getMap(slug: string, fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await client.GET("/maps/{slug}", {
    params: { path: { slug } },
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
