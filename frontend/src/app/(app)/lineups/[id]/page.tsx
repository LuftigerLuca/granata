import { Suspense } from "react";
import { LineupContent } from "@/components/lineups/lineup-page-content";

export default function LineupPage({ params }: PageProps<"/lineups/[id]">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <LineupContent params={params} />
      </Suspense>
    </main>
  );
}
