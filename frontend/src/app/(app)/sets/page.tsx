import { Suspense } from "react";
import { SetForm } from "@/components/sets/set-form";
import { SetList } from "@/components/sets/set-page-content";

export default function SetsPage() {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-8 p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Sets</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <SetList />
      </Suspense>
      <section aria-label="New set" className="flex flex-col gap-4">
        <h2 className="text-lg font-semibold">New set</h2>
        <SetForm />
      </section>
    </main>
  );
}
