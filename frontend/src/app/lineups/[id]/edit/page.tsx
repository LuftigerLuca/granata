import { Suspense } from "react";
import { EditLineupContent } from "@/components/lineups/lineup-page-content";

export default function EditLineupPage({
  params,
}: PageProps<"/lineups/[id]/edit">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <EditLineupContent params={params} />
      </Suspense>
    </main>
  );
}
