import { Suspense } from "react";
import { DemoContent } from "@/components/demos/demos-page-content";

export default function DemoPage({ params }: PageProps<"/demos/[id]">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-4 sm:p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <DemoContent params={params} />
      </Suspense>
    </main>
  );
}
