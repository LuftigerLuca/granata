import { Suspense } from "react";
import { SetContent } from "@/components/sets/set-page-content";

export default function SetPage({ params }: PageProps<"/sets/[id]">) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-6 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SetContent params={params} />
      </Suspense>
    </main>
  );
}
