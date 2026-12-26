import { Suspense } from "react";
import { TeamContent } from "@/components/teams/team-page-content";

export default function TeamPage({ params }: PageProps<"/teams/[id]">) {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-8 p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <TeamContent params={params} />
      </Suspense>
    </main>
  );
}
