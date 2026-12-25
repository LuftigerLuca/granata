import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { GRENADE_TYPES, LEARNING_STATUSES } from "@/lib/lineups/options";
import { getMaps } from "@/lib/maps";
import { getProgressSummary } from "@/lib/progress/queries";
import {
  sumCounts,
  type Counts,
  type ProgressCount,
} from "@/lib/progress/summary";
import { cn } from "@/lib/utils";

/** How many lineups are learned, for each map. Reads the session, so it needs a Suspense boundary. */
export async function ProgressContent() {
  const [counts, maps] = await Promise.all([getProgressSummary(), getMaps()]);
  if (counts.length === 0) {
    return (
      <div className="flex max-w-prose flex-col gap-2 text-center">
        <p className="font-medium">You have no lineups yet.</p>
        <Link href="/maps" className="text-sm underline">
          Browse the maps
        </Link>
      </div>
    );
  }
  const all = sumCounts(counts);
  return (
    <div className="flex w-full max-w-5xl flex-col gap-6">
      <div className="flex flex-col items-center gap-3 text-center">
        <p>{knownOf(all)}</p>
        {all.due > 0 ? (
          <Link href="/practice" className={cn(buttonVariants(), "h-11 px-4")}>
            {all.due === 1
              ? "Practice 1 due lineup"
              : `Practice ${all.due} due lineups`}
          </Link>
        ) : (
          <p className="text-sm text-muted-foreground">
            Nothing to practice today.
          </p>
        )}
      </div>
      <ul className="grid gap-4 md:grid-cols-2">
        {maps
          .map((map) => ({
            map,
            rows: counts.filter((count) => count.map === map.slug),
          }))
          .filter(({ rows }) => rows.length > 0)
          .map(({ map, rows }) => (
            <li key={map.slug}>
              <MapProgress slug={map.slug} name={map.name} rows={rows} />
            </li>
          ))}
      </ul>
    </div>
  );
}

function knownOf({ known, total }: Counts) {
  return total === 1
    ? `${known} of 1 lineup known`
    : `${known} of ${total} lineups known`;
}

function MapProgress({
  slug,
  name,
  rows,
}: {
  slug: string;
  name: string;
  rows: ProgressCount[];
}) {
  const sum = sumCounts(rows);
  return (
    <Card>
      <CardHeader>
        <CardTitle>
          <h2>
            <Link href={`/maps/${slug}`} className="underline">
              {name}
            </Link>
          </h2>
        </CardTitle>
        <CardDescription>{knownOf(sum)}</CardDescription>
      </CardHeader>
      <CardContent>
        <Table aria-label={`Progress on ${name}`}>
          <TableHeader>
            <TableRow>
              <TableHead>Grenade</TableHead>
              <TableHead className="text-right">
                {LEARNING_STATUSES.new}
              </TableHead>
              <TableHead className="text-right">
                {LEARNING_STATUSES.learning}
              </TableHead>
              <TableHead className="text-right">
                {LEARNING_STATUSES.known}
              </TableHead>
              <TableHead className="text-right">Due</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((row) => (
              <CountRow
                key={row.grenadeType}
                name={GRENADE_TYPES[row.grenadeType]}
                counts={row}
              />
            ))}
          </TableBody>
          {rows.length > 1 && (
            <TableFooter>
              <CountRow name="All" counts={sum} />
            </TableFooter>
          )}
        </Table>
      </CardContent>
    </Card>
  );
}

function CountRow({
  name,
  counts,
}: {
  name: string;
  counts: Omit<Counts, "total">;
}) {
  return (
    <TableRow>
      <TableHead scope="row">{name}</TableHead>
      {(["new", "learning", "known", "due"] as const).map((column) => (
        <TableCell key={column} className="text-right tabular-nums">
          {counts[column]}
        </TableCell>
      ))}
    </TableRow>
  );
}
