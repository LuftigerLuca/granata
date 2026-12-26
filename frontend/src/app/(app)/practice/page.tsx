import { Suspense } from "react";
import { PracticeContent } from "@/components/practice/practice-page-content";

export default function PracticePage() {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-4 sm:p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Practice</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <PracticeContent />
      </Suspense>
    </main>
  );
}
