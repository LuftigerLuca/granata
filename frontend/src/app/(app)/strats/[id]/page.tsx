import { Suspense } from "react";
import { StratContent } from "@/components/strats/strat-page-content";

export default function StratPage({ params }: PageProps<"/strats/[id]">) {
  return (
    <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <StratContent params={params} />
      </Suspense>
    </main>
  );
}
