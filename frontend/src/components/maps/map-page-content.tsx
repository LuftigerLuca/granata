import Link from "next/link";
import { LineupMap } from "@/components/lineups/lineup-map";
import { buttonVariants } from "@/components/ui/button";
import { getLineups } from "@/lib/lineups/queries";
import { getMap, getMaps } from "@/lib/maps";

/** The choice of maps and one map with the visitor's lineups. Reads the session, so it needs a Suspense boundary. */
export async function MapPageContent({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const [map, maps, lineups] = await Promise.all([
    getMap(slug),
    getMaps(),
    getLineups(),
  ]);
  return (
    <>
      <h1 className="text-2xl font-semibold tracking-tight">{map.name}</h1>
      <nav aria-label="Maps" className="w-full max-w-6xl">
        <ul className="flex flex-wrap justify-center gap-1">
          {maps.map(({ slug, name }) => (
            <li key={slug}>
              <Link
                href={`/maps/${slug}`}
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
      <LineupMap
        key={map.slug}
        map={map}
        lineups={lineups.filter((l) => l.map === map.slug)}
      />
    </>
  );
}
