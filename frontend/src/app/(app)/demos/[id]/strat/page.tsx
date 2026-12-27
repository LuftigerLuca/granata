import { Suspense } from "react";
import { DemoStratContent } from "@/components/demos/demos-page-content";

export default function DemoStratPage({
  params,
  searchParams,
}: PageProps<"/demos/[id]/strat">) {
  return (
    <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-4 p-4 sm:p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <DemoStratContent params={params} searchParams={searchParams} />
      </Suspense>
    </main>
  );
}
