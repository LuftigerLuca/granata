import { redirect } from "next/navigation";
import { authenticatedClient } from "@/lib/auth/session";

/** The visitor's lineups counted by map, grenade type and learning status. */
export async function getProgressSummary(fetchImpl?: typeof fetch) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data } = await client.GET("/progress", { headers });
  if (!data) {
    redirect("/login");
  }
  return data;
}
