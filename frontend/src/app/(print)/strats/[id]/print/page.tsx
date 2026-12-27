import { Suspense } from "react";
import { StratPrintContent } from "@/components/strats/strat-print-content";

/** Outside of the group (app), because paper needs no navigation. */
export default function StratPrintPage({
  params,
  searchParams,
}: PageProps<"/strats/[id]/print">) {
  return (
    <div className="paper flex-1 bg-background text-foreground">
      <main className="mx-auto w-full max-w-4xl p-6 print:max-w-none print:p-0">
        <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
          <StratPrintContent params={params} searchParams={searchParams} />
        </Suspense>
      </main>
    </div>
  );
}
