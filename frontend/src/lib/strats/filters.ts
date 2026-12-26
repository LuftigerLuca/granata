import type { SearchParams } from "@/lib/lineups/filters";
import { SIDES, valuesOf } from "@/lib/lineups/options";
import type { Strat } from "./schema";

export interface StratFilters {
  /** The slug of a map. */
  map?: string;
  side?: Strat["side"];
}

/** The filters of a URL. Anybody can edit a URL, so invalid values are ignored. */
export function parseStratFilters(
  params: SearchParams,
  maps: { slug: string }[],
): StratFilters {
  return {
    map: maps.find((map) => map.slug === params.map)?.slug,
    side: valuesOf(SIDES).find((side) => side === params.side),
  };
}

/** The address of the strats that match the filters. */
export function stratsPath({ map, side }: StratFilters) {
  const params = new URLSearchParams([
    ...(map ? [["map", map]] : []),
    ...(side ? [["side", side]] : []),
  ]);
  return params.size > 0 ? `/strats?${params}` : "/strats";
}
