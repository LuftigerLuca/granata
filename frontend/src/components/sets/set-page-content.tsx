import Link from "next/link";
import { DeleteSet } from "@/components/sets/delete-set";
import { SetForm } from "@/components/sets/set-form";
import { SetLineups } from "@/components/sets/set-lineups";
import { CopiedFrom } from "@/components/shares/copied-from";
import { ShareLink } from "@/components/shares/share-link";
import { buttonVariants } from "@/components/ui/button";
import { NO_FILTERS } from "@/lib/lineups/filters";
import { getLineups } from "@/lib/lineups/queries";
import { getMaps } from "@/lib/maps";
import { getSet, getSets } from "@/lib/sets/queries";
import { getShareToken } from "@/lib/shares/queries";
import { cn } from "@/lib/utils";

/** The visitor's sets as links. Reads the session, so it needs a Suspense boundary. */
export async function SetList() {
  const sets = await getSets();
  if (sets.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">You have no sets yet.</p>
    );
  }
  return (
    <ul className="grid gap-2">
      {sets.map((set) => (
        <li key={set.id}>
          <Link
            href={`/sets/${set.id}`}
            className="block rounded-lg border px-4 py-3 hover:bg-muted"
          >
            <span className="block font-medium break-words">{set.name}</span>
            <span className="text-sm text-muted-foreground">
              {set.lineupCount === 1
                ? "1 lineup"
                : `${set.lineupCount} lineups`}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

/** One set with its lineups. Reads the session, so it needs a Suspense boundary. */
export async function SetContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const [{ set, lineups }, library, maps, token] = await Promise.all([
    getSet(id),
    getLineups(undefined, NO_FILTERS),
    getMaps(),
    getShareToken("sets", id),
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
        <Link
          href={`/sets/${set.id}/edit`}
          className={cn(buttonVariants({ variant: "outline" }))}
        >
          Edit
        </Link>
      </div>
      <CopiedFrom owner={set.copiedFrom} />
      {set.description && (
        <p className="whitespace-pre-line break-words">{set.description}</p>
      )}
      <SetLineups
        setId={set.id}
        lineups={lineups}
        library={library}
        maps={maps}
      />
      <ShareLink kind="sets" id={set.id} token={token} />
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
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">Edit set</h1>
      <Link href={`/sets/${set.id}`} className="text-sm underline">
        Back to the set
      </Link>
      {/* A changed set starts a fresh form instead of showing old values. */}
      <SetForm key={`${set.id} ${set.updatedAt}`} set={set} />
      <DeleteSet set={set} />
    </>
  );
}
