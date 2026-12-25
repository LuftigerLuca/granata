import { Suspense } from "react";
import { SharedSetContent } from "@/components/shares/shared-page-content";

export default function SharedSetPage({
  params,
}: PageProps<"/shared/sets/[token]">) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-6 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SharedSetContent params={params} />
      </Suspense>
    </main>
  );
}
