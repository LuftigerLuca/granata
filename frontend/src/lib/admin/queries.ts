import { notFound, redirect } from "next/navigation";
import type { createApiClient } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";
import { authenticatedClient } from "@/lib/auth/session";

type Schemas = components["schemas"];
export type Account = Schemas["Account"];
export type IssuedInvitation = Schemas["IssuedInvitation"];
export type OwnedDemo = Schemas["OwnedDemo"];
export type PoolMap = Schemas["PoolMap"];
export type TagUsage = Schemas["TagUsage"];

type Client = ReturnType<typeof createApiClient>;

/**
 * Reads something that only admins see. For everybody else the page does not exist, and a
 * missing session sends the visitor to the login.
 */
async function read<T>(
  request: (
    client: Client,
    options: { headers: { cookie: string } },
  ) => Promise<{ data?: T; response: Response }>,
  fetchImpl?: typeof fetch,
) {
  const { client, headers } = await authenticatedClient(fetchImpl);
  const { data, response } = await request(client, { headers });
  if (response.status === 403) {
    notFound();
  }
  if (!data) {
    redirect("/login");
  }
  return data;
}

/** All accounts by name. */
export const getAccounts = (fetchImpl?: typeof fetch) =>
  read((client, options) => client.GET("/admin/users", options), fetchImpl);

/** All invitations, the newest first. */
export const getInvitations = (fetchImpl?: typeof fetch) =>
  read(
    (client, options) => client.GET("/admin/invitations", options),
    fetchImpl,
  );

/** The demos of all users, the newest first. */
export const getAllDemos = (fetchImpl?: typeof fetch) =>
  read((client, options) => client.GET("/admin/demos", options), fetchImpl);

/** The storage that is taken, in bytes. */
export const getStorage = (fetchImpl?: typeof fetch) =>
  read((client, options) => client.GET("/admin/storage", options), fetchImpl);

/** All maps in display order, also the inactive ones. */
export const getMapPool = (fetchImpl?: typeof fetch) =>
  read((client, options) => client.GET("/admin/maps", options), fetchImpl);

/** All tags by name. */
export const getAllTags = (fetchImpl?: typeof fetch) =>
  read((client, options) => client.GET("/admin/tags", options), fetchImpl);
