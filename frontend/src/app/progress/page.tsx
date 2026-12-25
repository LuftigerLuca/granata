import { Suspense } from "react";
import { ProgressContent } from "@/components/progress/progress-page-content";

export default function ProgressPage() {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-4 sm:p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Your progress</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <ProgressContent />
      </Suspense>
    </main>
  );
}
