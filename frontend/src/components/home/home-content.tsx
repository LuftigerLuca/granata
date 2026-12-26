import Link from "next/link";
import type { ReactNode } from "react";
import { InviteButton } from "@/components/auth/invite-button";
import { DueLineups } from "@/components/progress/due-lineups";
import { SetLinks } from "@/components/sets/set-links";
import { buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { LEARNING_STATUSES } from "@/lib/lineups/options";
import { getMaps } from "@/lib/maps";
import { getProgressSummary } from "@/lib/progress/queries";
import { knownOf, sumCounts, type Counts } from "@/lib/progress/summary";
import { getSets } from "@/lib/sets/queries";
import { cn } from "@/lib/utils";

/** The number of sets on the start page. */
const LATEST_SETS = 5;

/** What the visitor can do today. Reads the session, so it needs a Suspense boundary. */
export async function HomeContent() {
  const [counts, sets, maps] = await Promise.all([
    getProgressSummary(),
    getSets(),
    getMaps(),
  ]);
  const all = sumCounts(counts);
  return (
    <>
      <div className="grid gap-4 md:grid-cols-2">
        {all.total === 0 ? <FirstSteps /> : <Learning counts={all} />}
      </div>
      <section aria-labelledby="latest-sets" className="flex flex-col gap-3">
        <div className="flex items-baseline justify-between gap-4">
          <h2 id="latest-sets">Latest sets</h2>
          <Link href="/sets" className="text-sm underline">
            {sets.length === 0 ? "Create a set" : "All sets"}
          </Link>
        </div>
        {sets.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Sets group lineups, for example for an execute.
          </p>
        ) : (
          <SetLinks sets={sets.slice(0, LATEST_SETS)} maps={maps} />
        )}
      </section>
      <section
        aria-labelledby="invite"
        className="flex flex-col items-start gap-3 border-t pt-6"
      >
        <h2 id="invite" className="text-sm font-medium">
          Invite somebody
        </h2>
        <InviteButton />
      </section>
    </>
  );
}

function Learning({ counts }: { counts: Counts }) {
  return (
    <>
      <HomeCard title="Practice" description="Lineups to review today">
        <DueLineups due={counts.due} />
        {counts.due === 0 && (
          <Link
            href="/quiz"
            className={cn(buttonVariants({ variant: "outline" }), "h-11 px-4")}
          >
            Play the map quiz
          </Link>
        )}
        {counts.new === counts.total && (
          <p className="text-sm text-muted-foreground">
            Set the status of a lineup to “Learning” to practice it.
          </p>
        )}
      </HomeCard>
      <HomeCard title="Progress" description={knownOf(counts)}>
        <Progress
          aria-label="Known lineups"
          value={counts.known}
          max={counts.total}
          className="w-full"
        />
        <dl className="flex flex-wrap gap-6">
          {(["new", "learning", "known"] as const).map((status) => (
            <div key={status}>
              <dt className="text-sm text-muted-foreground">
                {LEARNING_STATUSES[status]}
              </dt>
              <dd className="text-lg font-medium tabular-nums">
                {counts[status]}
              </dd>
            </div>
          ))}
        </dl>
        <Link href="/progress" className="text-sm underline">
          Progress on each map
        </Link>
      </HomeCard>
    </>
  );
}

/** What to do without any lineups. */
function FirstSteps() {
  return (
    <>
      <HomeCard
        title="Add your first lineup"
        description="Pick the throw position and the target on the radar of a map."
      >
        <Link href="/maps" className={cn(buttonVariants(), "h-11 px-4")}>
          Choose a map
        </Link>
      </HomeCard>
      <HomeCard
        title="Take lineups from a demo"
        description="Upload a CS2 demo and pick the grenades that you want to learn."
      >
        <Link
          href="/demos"
          className={cn(buttonVariants({ variant: "outline" }), "h-11 px-4")}
        >
          Upload a demo
        </Link>
      </HomeCard>
    </>
  );
}

function HomeCard({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h2>{title}</h2>
        </CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col items-start gap-4">
        {children}
      </CardContent>
    </Card>
  );
}
