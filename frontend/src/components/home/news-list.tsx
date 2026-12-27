import Link from "next/link";
import { mapName } from "@/lib/maps";
import type { NewsEntry } from "@/lib/news";

const KINDS = {
  lineup: { label: "Lineup", path: "/lineups" },
  set: { label: "Set", path: "/sets" },
  strat: { label: "Strat", path: "/strats" },
};

/** New content of other users as links. Several lineups of one user lead to their map. */
export function NewsList({
  entries,
  maps,
}: {
  entries: NewsEntry[];
  maps: { slug: string; name: string }[];
}) {
  return (
    <ul className="grid gap-2">
      {entries.map((entry) => {
        const { label, path } = KINDS[entry.kind];
        const several = entry.count > 1;
        return (
          <li key={entry.id}>
            <Link
              href={several ? `/maps/${entry.map}` : `${path}/${entry.id}`}
              className="block rounded-lg border bg-card px-4 py-3 transition-colors hover:border-primary/60 hover:bg-muted"
            >
              <span className="block font-medium break-words">
                {several ? `${entry.count} new lineups` : entry.title}
              </span>
              <span className="text-sm break-words text-muted-foreground">
                {[
                  !several && label,
                  mapName(maps, entry.map),
                  `by ${entry.owner}`,
                  entry.createdAt.slice(0, 10),
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
