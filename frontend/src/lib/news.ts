import { redirect } from "next/navigation";
import type { components } from "@/lib/api/schema";
import { authenticatedClient } from "@/lib/auth/session";

export type NewsEntry = components["schemas"]["NewsEntry"];

/** What other users have added since the last visit, the newest first. */
export async function getNews(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/news", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}
