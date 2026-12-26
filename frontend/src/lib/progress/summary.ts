import type { components } from "@/lib/api/schema";

export type ProgressCount = components["schemas"]["ProgressCount"];
export type Counts = Pick<
  ProgressCount,
  "new" | "learning" | "known" | "due"
> & { total: number };

/** The sum of the counts, with the number of all lineups. */
export function sumCounts(
  counts: readonly Omit<ProgressCount, "map" | "grenadeType">[],
): Counts {
  const sum = { new: 0, learning: 0, known: 0, due: 0, total: 0 };
  for (const count of counts) {
    sum.new += count.new;
    sum.learning += count.learning;
    sum.known += count.known;
    sum.due += count.due;
    // Due lineups have one of the three statuses as well.
    sum.total += count.new + count.learning + count.known;
  }
  return sum;
}

/** How many of the lineups are known, as text. */
export function knownOf({ known, total }: Counts) {
  return total === 1
    ? `${known} of 1 lineup known`
    : `${known} of ${total} lineups known`;
}
