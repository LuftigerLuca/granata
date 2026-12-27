import { Suspense } from "react";
import { AllDemosContent } from "@/components/admin/admin-page-content";

export default function AllDemosPage() {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 p-4 sm:p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <AllDemosContent />
      </Suspense>
    </main>
  );
}
