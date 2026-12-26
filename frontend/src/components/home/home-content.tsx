import Link from "next/link";
import { InviteButton } from "@/components/auth/invite-button";
import { SetLinks } from "@/components/sets/set-links";
import { buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { hasOwnLineups } from "@/lib/lineups/queries";
import { getMaps } from "@/lib/maps";
import { getSets } from "@/lib/sets/queries";
import { cn } from "@/lib/utils";

/** The number of sets on the start page. */
const LATEST_SETS = 5;

/** What follows the maps on the start page. Reads the session, so it needs a Suspense boundary. */
export async function HomeContent() {
  const [started, sets, maps] = await Promise.all([
    hasOwnLineups(),
    getSets(),
    getMaps(),
  ]);
  return (
    <>
      {!started && <FirstLineups />}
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

/** How to get own lineups, for a visitor without any. */
function FirstLineups() {
  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h2>Take lineups from a demo</h2>
        </CardTitle>
        <CardDescription>
          Upload a CS2 demo and pick the grenades that you want to keep. Or open
          a map and add a lineup by hand.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Link
          href="/demos"
          className={cn(buttonVariants({ variant: "outline" }), "h-11 px-4")}
        >
          Upload a demo
        </Link>
      </CardContent>
    </Card>
  );
}
