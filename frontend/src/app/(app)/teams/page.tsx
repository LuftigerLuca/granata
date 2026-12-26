import { Suspense } from "react";
import { TeamForm } from "@/components/teams/team-form";
import { TeamList } from "@/components/teams/team-page-content";

export default function TeamsPage() {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col gap-8 p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Teams</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <TeamList />
      </Suspense>
      <section aria-label="New team" className="flex flex-col gap-4">
        <h2 className="text-lg font-semibold">New team</h2>
        <TeamForm />
      </section>
    </main>
  );
}
