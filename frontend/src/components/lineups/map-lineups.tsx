import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { getLineups } from "@/lib/lineups/queries";

/** The visitor's lineups on one map, as links to edit them, and the way to a new one. */
export async function MapLineups({ mapSlug }: { mapSlug: string }) {
  const lineups = (await getLineups()).filter((l) => l.map === mapSlug);
  return (
    <section
      aria-label="Your lineups"
      className="flex w-full max-w-3xl flex-col gap-3"
    >
      <div className="flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Your lineups</h2>
        <Link
          href={`/maps/${mapSlug}/lineups/new`}
          className={buttonVariants()}
        >
          New lineup
        </Link>
      </div>
      {lineups.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          You have no lineups on this map yet.
        </p>
      ) : (
        <ul className="grid gap-2">
          {lineups.map((lineup) => (
            <li key={lineup.id}>
              <Link
                href={`/lineups/${lineup.id}/edit`}
                className="block rounded-lg border px-4 py-3 font-medium hover:bg-muted"
              >
                {lineup.title}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
