import { Suspense } from "react";
import { SharedSetLineupContent } from "@/components/shares/shared-page-content";

export default function SharedSetLineupPage({
  params,
}: PageProps<"/shared/sets/[token]/lineups/[lineupId]">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SharedSetLineupContent params={params} />
      </Suspense>
    </main>
  );
}
