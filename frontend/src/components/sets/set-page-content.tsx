import Link from "next/link";
import { notFound } from "next/navigation";
import { ForeignNotice } from "@/components/admin/foreign-notice";
import { DeleteSet } from "@/components/sets/delete-set";
import { SetForm } from "@/components/sets/set-form";
import { SetLineups } from "@/components/sets/set-lineups";
import { SetLinks } from "@/components/sets/set-links";
import { CopiedFrom } from "@/components/shares/copied-from";
import { ShareLink } from "@/components/shares/share-link";
import { buttonVariants } from "@/components/ui/button";
import { NO_FILTERS } from "@/lib/lineups/filters";
import { getLineups } from "@/lib/lineups/queries";
import { getMaps, mapName } from "@/lib/maps";
import { getSet, getSets } from "@/lib/sets/queries";
import { getShareToken } from "@/lib/shares/queries";
import { cn } from "@/lib/utils";

/** The form for a new set. Reads the session, so it needs a Suspense boundary. */
export async function NewSet() {
  return <SetForm maps={await getMaps()} />;
}

/** The sets of all users as links, grouped by map. Reads the session, so it needs a Suspense boundary. */
export async function SetList() {
  const [sets, maps] = await Promise.all([getSets(), getMaps()]);
  if (sets.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">There are no sets yet.</p>
    );
  }
  // In the order of the maps; sets of maps that are no longer active come last.
  const slugs = new Set(
    [...maps, ...sets.map((s) => ({ slug: s.map }))].map((m) => m.slug),
  );
  return [...slugs]
    .map((slug) => ({ slug, onMap: sets.filter((s) => s.map === slug) }))
    .filter(({ onMap }) => onMap.length > 0)
    .map(({ slug, onMap }) => (
      <section
        key={slug}
        aria-labelledby={`sets-${slug}`}
        className="flex flex-col gap-3"
      >
        <h2 id={`sets-${slug}`}>{mapName(maps, slug)}</h2>
        <SetLinks sets={onMap} />
      </section>
    ));
}

/** One set with its lineups. Reads the session, so it needs a Suspense boundary. */
export async function SetContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const [{ set, lineups }, maps] = await Promise.all([getSet(id), getMaps()]);
  // Only the owner can share it, also when an admin can change it.
  const own = !set.owner;
  const [library, token] = await Promise.all([
    set.editable ? getLineups(set.map, NO_FILTERS) : [],
    own ? getShareToken("sets", id) : undefined,
  ]);
  const map = { slug: set.map, name: mapName(maps, set.map) };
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
          <h1 className="normal-case break-words">{set.name}</h1>
          <p className="text-sm text-muted-foreground">
            <Link href={`/maps/${map.slug}`} className="underline">
              {map.name}
            </Link>
          </p>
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
          {`Set of ${set.owner}`}
        </p>
      )}
      {set.editable && <ForeignNotice kind="set" owner={set.owner} />}
      <CopiedFrom owner={set.copiedFrom} />
      {set.description && (
        <p className="whitespace-pre-line break-words">{set.description}</p>
      )}
      <SetLineups
        setId={set.id}
        lineups={lineups}
        library={library}
        map={map}
        editable={set.editable}
      />
      {own && <ShareLink kind="sets" id={set.id} token={token} />}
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
  const [{ set }, maps] = await Promise.all([getSet(id), getMaps()]);
  if (!set.editable) {
    notFound();
  }
  return (
    <>
      <h1>Edit set</h1>
      <Link href={`/sets/${set.id}`} className="text-sm underline">
        Back to the set
      </Link>
      <ForeignNotice kind="set" owner={set.owner} />
      <p className="text-sm text-muted-foreground">
        {`Map: ${mapName(maps, set.map)}. The map of a set cannot be changed.`}
      </p>
      {/* A changed set starts a fresh form instead of showing old values. */}
      <SetForm key={`${set.id} ${set.updatedAt}`} set={set} />
      <DeleteSet set={set} />
    </>
  );
}
