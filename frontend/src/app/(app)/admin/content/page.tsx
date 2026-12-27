import { Suspense } from "react";
import { MapsAndTagsContent } from "@/components/admin/admin-page-content";

export default function MapsAndTagsPage() {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 p-4 sm:p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <MapsAndTagsContent />
      </Suspense>
    </main>
  );
}
