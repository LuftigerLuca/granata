import { Suspense } from "react";
import { MapList } from "@/components/maps/map-list";

export default function MapsPage() {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Maps</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <MapList />
      </Suspense>
    </main>
  );
}
