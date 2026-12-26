import { Suspense } from "react";
import { NewLineupContent } from "@/components/lineups/lineup-page-content";

export default function NewLineupPage({
  params,
}: PageProps<"/maps/[slug]/lineups/new">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <NewLineupContent params={params} />
      </Suspense>
    </main>
  );
}
