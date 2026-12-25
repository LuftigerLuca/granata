import { LineupForm } from "@/components/lineups/lineup-form";
import { LineupMedia } from "@/components/lineups/lineup-media";
import { getLineup } from "@/lib/lineups/queries";
import { getMap } from "@/lib/maps";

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
      <h1 className="text-2xl font-semibold tracking-tight">
        New lineup on {map.name}
      </h1>
      <LineupForm key={map.slug} map={map} />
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
  const map = await getMap(lineup.map);
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">Edit lineup</h1>
      {/* A changed lineup starts a fresh form instead of showing old values. */}
      <LineupForm
        key={`${lineup.id} ${lineup.updatedAt}`}
        map={map}
        lineup={lineup}
      >
        <LineupMedia lineupId={lineup.id} media={lineup.media} />
      </LineupForm>
    </>
  );
}
