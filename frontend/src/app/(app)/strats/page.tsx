import { Suspense } from "react";
import { NewStrat, StratList } from "@/components/strats/strat-page-content";

export default function StratsPage({ searchParams }: PageProps<"/strats">) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-8 p-6">
      <h1>Strats</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <StratList searchParams={searchParams} />
      </Suspense>
      <section aria-label="New strat" className="flex flex-col gap-4">
        <h2>New strat</h2>
        <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
          <NewStrat />
        </Suspense>
      </section>
    </main>
  );
}
