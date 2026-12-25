import { Suspense } from "react";
import { EditSetContent } from "@/components/sets/set-page-content";

export default function EditSetPage({ params }: PageProps<"/sets/[id]/edit">) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-6 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <EditSetContent params={params} />
      </Suspense>
    </main>
  );
}
