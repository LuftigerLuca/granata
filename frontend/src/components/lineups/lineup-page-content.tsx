import Link from "next/link";
import { notFound } from "next/navigation";
import { ForeignNotice } from "@/components/admin/foreign-notice";
import { LineupCommands } from "@/components/lineups/lineup-commands";
import { LineupDetails } from "@/components/lineups/lineup-details";
import { LineupForm } from "@/components/lineups/lineup-form";
import { LineupMedia } from "@/components/lineups/lineup-media";
import { LineupFavorite } from "@/components/lineups/lineup-favorite";
import { LineupPractice } from "@/components/lineups/lineup-practice";
import { ShareLink } from "@/components/shares/share-link";
import { buttonVariants } from "@/components/ui/button";
import { getLineup } from "@/lib/lineups/queries";
import { getMap } from "@/lib/maps";
import { getShareToken } from "@/lib/shares/queries";
import { cn } from "@/lib/utils";

/** The form for a new lineup on a map. Reads the session, so it needs a Suspense boundary. */
export async function NewLineupContent({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const map = await getMap(slug);
  return (
    <>
      <h1>New lineup on {map.name}</h1>
      <LineupForm key={map.slug} map={map} />
    </>
  );
}

/** One lineup with everything about it. Reads the session, so it needs a Suspense boundary. */
export async function LineupContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const lineup = await getLineup(id);
  // Only the owner can share it, also when an admin can change it.
  const own = !lineup.owner;
  const [map, token] = await Promise.all([
    getMap(lineup.map),
    own ? getShareToken("lineups", id) : undefined,
  ]);
  return (
    <>
      <div className="flex w-full max-w-6xl flex-wrap items-center justify-between gap-4">
        <div className="min-w-0">
          <Link
            href={`/maps/${map.slug}`}
            className="text-sm text-muted-foreground underline"
          >
            {map.name}
          </Link>
          <h1 className="normal-case break-words">{lineup.title}</h1>
        </div>
        <div className="flex items-center gap-3">
          <LineupFavorite lineup={lineup} />
          {lineup.editable && (
            <Link
              href={`/lineups/${lineup.id}/edit`}
              className={cn(buttonVariants({ variant: "outline" }))}
            >
              Edit
            </Link>
          )}
        </div>
      </div>
      {lineup.editable && <ForeignNotice kind="lineup" owner={lineup.owner} />}
      <LineupDetails lineup={lineup} map={map} />
      <LineupPractice lineup={lineup} />
      {own && (
        <div className="w-full max-w-6xl">
          <ShareLink kind="lineups" id={lineup.id} token={token} />
        </div>
      )}
    </>
  );
}

/** The form for a stored lineup. Reads the session, so it needs a Suspense boundary. */
export async function EditLineupContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const lineup = await getLineup(id);
  if (!lineup.editable) {
    notFound();
  }
  const map = await getMap(lineup.map);
  return (
    <>
      <h1>Edit lineup</h1>
      <Link href={`/lineups/${lineup.id}`} className="text-sm underline">
        Back to the lineup
      </Link>
      <ForeignNotice kind="lineup" owner={lineup.owner} />
      {/* A changed lineup starts a fresh form instead of showing old values. */}
      <LineupForm
        key={`${lineup.id} ${lineup.updatedAt}`}
        map={map}
        lineup={lineup}
      >
        <LineupCommands lineup={lineup} />
        <LineupMedia lineupId={lineup.id} media={lineup.media} />
      </LineupForm>
    </>
  );
}
