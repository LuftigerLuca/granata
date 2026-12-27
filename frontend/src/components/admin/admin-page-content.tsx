import type { ComponentProps } from "react";
import { AccountList } from "@/components/admin/account-list";
import { AdminList, AdminRow } from "@/components/admin/admin-list";
import { AdminSection } from "@/components/admin/admin-section";
import { DeleteButton } from "@/components/admin/delete-button";
import { MapSwitch } from "@/components/admin/map-switch";
import { RenameTag } from "@/components/admin/rename-tag";
import { Badge } from "@/components/ui/badge";
import {
  getAccounts,
  getAllDemos,
  getAllTags,
  getInvitations,
  getMapPool,
  getStorage,
  type IssuedInvitation,
} from "@/lib/admin/queries";
import { getCurrentUser } from "@/lib/auth/session";
import { DEMO_PROBLEMS, DEMO_STATUSES, megabytes } from "@/lib/demos/labels";

/** All accounts. Reads the session, so it needs a Suspense boundary. */
export async function AccountsContent() {
  const [accounts, me] = await Promise.all([getAccounts(), getCurrentUser()]);
  return (
    <AdminSection title="Accounts">
      <AccountList accounts={accounts} me={me.id} />
    </AdminSection>
  );
}

const INVITATION_STATUSES: Record<
  IssuedInvitation["status"],
  { label: string; variant: ComponentProps<typeof Badge>["variant"] }
> = {
  open: { label: "Open", variant: "default" },
  used: { label: "Redeemed", variant: "secondary" },
  expired: { label: "Expired", variant: "outline" },
};

/** All invitations. Reads the session, so it needs a Suspense boundary. */
export async function InvitationsContent() {
  const invitations = await getInvitations();
  return (
    <AdminSection title="Invitations">
      <p className="text-sm text-muted-foreground">
        Everybody can invite somebody on the start page. A code is shown only
        when it is created.
      </p>
      {invitations.length === 0 && <Empty>There are no invitations yet.</Empty>}
      <AdminList label="Invitations">
        {invitations.map((invitation) => {
          const { id, status, createdBy, usedBy } = invitation;
          const created = invitation.createdAt.slice(0, 10);
          const name = createdBy
            ? `From ${createdBy}, ${created}`
            : `Without a creator, ${created}`;
          return (
            <AdminRow
              key={id}
              name={name}
              badges={
                <Badge variant={INVITATION_STATUSES[status].variant}>
                  {INVITATION_STATUSES[status].label}
                </Badge>
              }
              details={
                status === "used"
                  ? `Redeemed by ${usedBy ?? "a deleted account"}`
                  : `${status === "open" ? "Expires" : "Expired"} on ${invitation.expiresAt.slice(0, 10)}`
              }
              actions={
                status === "open" && (
                  <DeleteButton
                    path="/admin/invitations/{id}"
                    id={id}
                    trigger="Revoke"
                    triggerLabel={`Revoke the invitation: ${name}`}
                    title="Revoke this invitation?"
                    description="Nobody can register with its code any more."
                  />
                )
              }
            />
          );
        })}
      </AdminList>
    </AdminSection>
  );
}

/** The storage and the demos of all users. Reads the session, so it needs a Suspense boundary. */
export async function AllDemosContent() {
  const [demos, storage] = await Promise.all([getAllDemos(), getStorage()]);
  return (
    <AdminSection title="Demos and storage">
      <section aria-labelledby="storage" className="flex flex-col gap-3">
        <h2 id="storage">Storage</h2>
        <dl className="grid gap-3 sm:grid-cols-3">
          {[
            ["Screenshots", storage.screenshots],
            ["Unfinished demos", storage.demos],
            ["Database", storage.database],
          ].map(([term, bytes]) => (
            <div key={term} className="rounded-lg border bg-card p-4">
              <dt className="text-sm text-muted-foreground">{term}</dt>
              <dd className="text-lg font-medium">
                {bytes === undefined
                  ? "Not available"
                  : megabytes(Number(bytes))}
              </dd>
            </div>
          ))}
        </dl>
      </section>
      <section aria-labelledby="demos" className="flex flex-col gap-3">
        <h2 id="demos">Demos</h2>
        {demos.length === 0 && <Empty>There are no demos.</Empty>}
        <AdminList label="Demos">
          {demos.map((demo) => (
            <AdminRow
              key={demo.id}
              name={demo.fileName}
              badges={
                <Badge variant={DEMO_STATUSES[demo.status].variant}>
                  {DEMO_STATUSES[demo.status].label}
                </Badge>
              }
              details={
                <>
                  <p>
                    {`${demo.owner} · ${megabytes(demo.size)} · ${demo.createdAt.slice(0, 10)}`}
                  </p>
                  {demo.problem && <p>{DEMO_PROBLEMS[demo.problem]}</p>}
                </>
              }
              actions={
                <DeleteButton
                  path="/admin/demos/{id}"
                  id={demo.id}
                  trigger="Delete"
                  triggerLabel={`Delete ${demo.fileName} of ${demo.owner}`}
                  title="Delete this demo?"
                  description={`“${demo.fileName}” of ${demo.owner} is deleted for good. Lineups that were taken from it stay.`}
                />
              }
            />
          ))}
        </AdminList>
      </section>
    </AdminSection>
  );
}

/** The maps and the tags. Reads the session, so it needs a Suspense boundary. */
export async function MapsAndTagsContent() {
  const [maps, tags] = await Promise.all([getMapPool(), getAllTags()]);
  return (
    <AdminSection title="Maps and tags">
      <section aria-labelledby="maps" className="flex flex-col gap-3">
        <h2 id="maps">Maps</h2>
        <AdminList label="Maps">
          {maps.map((map) => (
            <AdminRow
              key={map.id}
              name={map.name}
              badges={
                <Badge variant={map.active ? "default" : "outline"}>
                  {map.active ? "Active" : "Inactive"}
                </Badge>
              }
              actions={<MapSwitch map={map} />}
            />
          ))}
        </AdminList>
      </section>
      <section aria-labelledby="tags" className="flex flex-col gap-3">
        <h2 id="tags">Tags</h2>
        {tags.length === 0 && <Empty>There are no tags yet.</Empty>}
        <AdminList label="Tags">
          {tags.map((tag) => {
            const lineups =
              tag.lineups === 1 ? "1 lineup" : `${tag.lineups} lineups`;
            return (
              <AdminRow
                key={tag.id}
                name={tag.name}
                details={lineups}
                actions={
                  <>
                    <RenameTag tag={tag} />
                    <DeleteButton
                      path="/admin/tags/{id}"
                      id={tag.id}
                      trigger="Delete"
                      triggerLabel={`Delete ${tag.name}`}
                      title="Delete this tag?"
                      description={`“${tag.name}” is taken away from ${lineups}. The lineups stay.`}
                    />
                  </>
                }
              />
            );
          })}
        </AdminList>
      </section>
    </AdminSection>
  );
}

function Empty({ children }: { children: string }) {
  return <p className="text-sm text-muted-foreground">{children}</p>;
}
