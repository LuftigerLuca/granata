import { Suspense } from "react";
import { MapPageContent } from "@/components/maps/map-page-content";

export default function MapPage({
  params,
  searchParams,
}: PageProps<"/maps/[slug]">) {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <MapPageContent params={params} searchParams={searchParams} />
      </Suspense>
    </main>
  );
}
