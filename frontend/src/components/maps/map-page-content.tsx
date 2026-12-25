import Link from "next/link";
import { LineupFilters } from "@/components/lineups/lineup-filters";
import { LineupMap } from "@/components/lineups/lineup-map";
import { buttonVariants } from "@/components/ui/button";
import {
  parseFilters,
  toQuery,
  type SearchParams,
} from "@/lib/lineups/filters";
import { getLineups, getTags } from "@/lib/lineups/queries";
import { getMap, getMaps } from "@/lib/maps";

/** The choice of maps and one map with the visitor's lineups, filtered by the query of the URL. Reads the session, so it needs a Suspense boundary. */
export async function MapPageContent({
  params,
  searchParams,
}: {
  params: Promise<{ slug: string }>;
  searchParams: Promise<SearchParams>;
}) {
  const { slug } = await params;
  const filters = parseFilters(await searchParams);
  const query = toQuery(filters);
  const [map, maps, lineups, tags] = await Promise.all([
    getMap(slug),
    getMaps(),
    getLineups(slug, filters),
    getTags(slug),
  ]);
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">{map.name}</h1>
      <nav aria-label="Maps" className="w-full max-w-6xl">
        <ul className="flex flex-wrap justify-center gap-1">
          {maps.map(({ slug, name }) => (
            <li key={slug}>
              <Link
                href={`/maps/${slug}${query}`}
                aria-current={slug === map.slug ? "page" : undefined}
                className={buttonVariants({
                  variant: slug === map.slug ? "secondary" : "ghost",
                  size: "sm",
                })}
              >
                {name}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <LineupFilters
        path={`/maps/${map.slug}`}
        filters={filters}
        tags={tags}
        count={lineups.length}
      />
      <LineupMap
        key={map.slug}
        map={map}
        lineups={lineups}
        filtered={query !== ""}
      />
    </>
  );
}
