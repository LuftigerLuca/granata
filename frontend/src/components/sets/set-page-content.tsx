import Link from "next/link";
import { notFound } from "next/navigation";
import { DeleteSet } from "@/components/sets/delete-set";
import { SetForm } from "@/components/sets/set-form";
import { SetLineups } from "@/components/sets/set-lineups";
import { SetLinks } from "@/components/sets/set-links";
import { SetTeam } from "@/components/sets/set-team";
import { CopiedFrom } from "@/components/shares/copied-from";
import { ShareLink } from "@/components/shares/share-link";
import { buttonVariants } from "@/components/ui/button";
import { NO_FILTERS } from "@/lib/lineups/filters";
import { getLineups } from "@/lib/lineups/queries";
import { getMaps } from "@/lib/maps";
import { getSet, getSets } from "@/lib/sets/queries";
import type { LineupSet } from "@/lib/sets/schema";
import { getShareToken } from "@/lib/shares/queries";
import { getTeams } from "@/lib/teams/queries";
import { cn } from "@/lib/utils";

/** The sets of the visitor and of their teams as links. Reads the session, so it needs a Suspense boundary. */
export async function SetList() {
  const sets = await getSets();
  if (sets.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">You have no sets yet.</p>
    );
  }
  return <SetLinks sets={sets} />;
}

/** One set with its lineups. Reads the session, so it needs a Suspense boundary. */
export async function SetContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const [{ set, lineups }, library, maps] = await Promise.all([
    getSet(id),
    getLineups(undefined, NO_FILTERS),
    getMaps(),
  ]);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="min-w-0">
          <Link
            href="/sets"
            className="text-sm text-muted-foreground underline"
          >
            Sets
          </Link>
          <h1 className="text-2xl font-semibold tracking-tight break-words">
            {set.name}
          </h1>
        </div>
        {set.editable && (
          <Link
            href={`/sets/${set.id}/edit`}
            className={cn(buttonVariants({ variant: "outline" }))}
          >
            Edit
          </Link>
        )}
      </div>
      {set.owner && (
        <p className="text-sm break-words text-muted-foreground">
          {`Set of ${set.owner} in “${set.team?.name}”`}
        </p>
      )}
      <CopiedFrom owner={set.copiedFrom} />
      {set.description && (
        <p className="whitespace-pre-line break-words">{set.description}</p>
      )}
      <SetLineups
        setId={set.id}
        lineups={lineups}
        library={library}
        maps={maps}
        editable={set.editable}
      />
      {!set.owner && <SetSharing set={set} />}
    </>
  );
}

/** Who else can see the set, which only its owner decides. */
async function SetSharing({ set }: { set: LineupSet }) {
  const [teams, token] = await Promise.all([
    getTeams(),
    getShareToken("sets", set.id),
  ]);
  return (
    <>
      {/* A set that changed its team starts over. */}
      <SetTeam key={set.team?.id} set={set} teams={teams} />
      <ShareLink
        kind="sets"
        id={set.id}
        token={token}
        inTeam={set.team !== undefined}
      />
    </>
  );
}

/** The form for a stored set. Reads the session, so it needs a Suspense boundary. */
export async function EditSetContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const { set } = await getSet(id);
  if (!set.editable) {
    notFound();
  }
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">Edit set</h1>
      <Link href={`/sets/${set.id}`} className="text-sm underline">
        Back to the set
      </Link>
      {/* A changed set starts a fresh form instead of showing old values. */}
      <SetForm key={`${set.id} ${set.updatedAt}`} set={set} />
      {!set.owner && <DeleteSet set={set} />}
    </>
  );
}
