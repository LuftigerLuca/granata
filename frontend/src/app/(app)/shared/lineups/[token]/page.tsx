import { Suspense } from "react";
import { SharedLineupContent } from "@/components/shares/shared-page-content";

export default function SharedLineupPage({
  params,
}: PageProps<"/shared/lineups/[token]">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SharedLineupContent params={params} />
      </Suspense>
    </main>
  );
}
