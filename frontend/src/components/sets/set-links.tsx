import Link from "next/link";
import { mapName } from "@/lib/maps";
import type { LineupSet } from "@/lib/sets/schema";

/** Sets as links, with their size, their owner and, with the maps given, their map. */
export function SetLinks({
  sets,
  maps,
}: {
  sets: LineupSet[];
  maps?: { slug: string; name: string }[];
}) {
  return (
    <ul className="grid gap-2">
      {sets.map((set) => (
        <li key={set.id}>
          <Link
            href={`/sets/${set.id}`}
            className="block rounded-lg border bg-card px-4 py-3 transition-colors hover:border-primary/60 hover:bg-muted"
          >
            <span className="block font-medium break-words">{set.name}</span>
            <span className="text-sm break-words text-muted-foreground">
              {[
                maps && mapName(maps, set.map),
                set.lineupCount === 1
                  ? "1 lineup"
                  : `${set.lineupCount} lineups`,
                set.owner && `by ${set.owner}`,
              ]
                .filter(Boolean)
                .join(" · ")}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
