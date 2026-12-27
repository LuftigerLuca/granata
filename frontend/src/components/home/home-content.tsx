import Link from "next/link";
import { InviteButton } from "@/components/auth/invite-button";
import { NewsList } from "@/components/home/news-list";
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
import { getNews } from "@/lib/news";
import { cn } from "@/lib/utils";

/** What follows the maps on the start page. Reads the session, so it needs a Suspense boundary. */
export async function HomeContent() {
  const [started, news, maps] = await Promise.all([
    hasOwnLineups(),
    getNews(),
    getMaps(),
  ]);
  return (
    <>
      {!started && <FirstLineups />}
      <section aria-labelledby="news" className="flex flex-col gap-3">
        <h2 id="news">New since your last visit</h2>
        {news.total === 0 ? (
          <p className="text-sm text-muted-foreground">
            Nobody has added anything since then.
          </p>
        ) : (
          <NewsList entries={news.items} maps={maps} />
        )}
        {news.total > news.items.length && (
          <p className="text-sm text-muted-foreground">
            The newest {news.items.length} of {news.total} entries.
          </p>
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
