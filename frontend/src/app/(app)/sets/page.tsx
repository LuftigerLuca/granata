import { Suspense } from "react";
import { NewSet, SetList } from "@/components/sets/set-page-content";

export default function SetsPage() {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-8 p-6">
      <h1>Sets</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SetList />
      </Suspense>
      <section aria-label="New set" className="flex flex-col gap-4">
        <h2>New set</h2>
        <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
          <NewSet />
        </Suspense>
      </section>
    </main>
  );
}
