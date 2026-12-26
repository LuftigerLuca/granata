import { Suspense } from "react";
import { EditStratContent } from "@/components/strats/strat-page-content";

export default function EditStratPage({
  params,
}: PageProps<"/strats/[id]/edit">) {
  return (
    <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <EditStratContent params={params} />
      </Suspense>
    </main>
  );
}
