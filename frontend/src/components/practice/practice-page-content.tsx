import Link from "next/link";
import { PracticeSession } from "@/components/practice/practice-session";
import { getDueLineups } from "@/lib/lineups/queries";
import { getMaps } from "@/lib/maps";

/** A session with the lineups that are due today. Reads the session, so it needs a Suspense boundary. */
export async function PracticeContent() {
  const [{ items, hasMore }, maps] = await Promise.all([
    getDueLineups(),
    getMaps(),
  ]);
  const cards = items.flatMap((lineup) => {
    const map = maps.find((m) => m.slug === lineup.map);
    return map ? [{ lineup, map }] : [];
  });
  if (cards.length === 0) {
    return (
      <div className="flex max-w-prose flex-col gap-2 text-center">
        <p className="font-medium">Nothing to practice today.</p>
        <p className="text-sm text-muted-foreground">
          Set the status of a lineup to “Learning” to practice it here.
        </p>
        <Link href="/maps" className="text-sm underline">
          Browse the maps
        </Link>
      </div>
    );
  }
  return (
    // Other cards are another session.
    <PracticeSession
      key={cards.map(({ lineup }) => lineup.id).join()}
      cards={cards}
      hasMore={hasMore}
    />
  );
}
