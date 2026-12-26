import { Suspense } from "react";
import { HomeContent } from "@/components/home/home-content";
import { MapList } from "@/components/maps/map-list";

export default function Home() {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 p-4 sm:p-6">
      <h1>Maps</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <MapList />
      </Suspense>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <HomeContent />
      </Suspense>
    </main>
  );
}
