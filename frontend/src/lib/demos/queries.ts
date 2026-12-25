import { redirect } from "next/navigation";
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
