import { SIDES } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";

const COLORS: Record<Lineup["side"], string> = {
  t: "text-side-t",
  ct: "text-side-ct",
};

/** The name of a side in its color. */
export function SideName({ side }: { side: Lineup["side"] }) {
  return <span className={`font-semibold ${COLORS[side]}`}>{SIDES[side]}</span>;
}
