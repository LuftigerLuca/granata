import { Suspense } from "react";
import { DemosContent } from "@/components/demos/demos-page-content";

export default function DemosPage() {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-4 sm:p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Your demos</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <DemosContent />
      </Suspense>
    </main>
  );
}
