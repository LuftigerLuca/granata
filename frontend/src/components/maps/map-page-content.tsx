import { MapLineups } from "@/components/lineups/map-lineups";
import { MapExplorer } from "@/components/maps/map-explorer";
import { getMap } from "@/lib/maps";

/** The title, the map and the lineups of one map page. Reads the session, so it needs a Suspense boundary. */
export async function MapPageContent({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const map = await getMap(slug);
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">{map.name}</h1>
      <MapExplorer key={map.slug} map={map} />
      <MapLineups mapSlug={map.slug} />
    </>
  );
}
