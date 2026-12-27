import { GRENADE_TYPES, SIDES, valuesOf } from "./options";
import { MAX_TAGS, TAG, type Lineup } from "./schema";

/** The query of a URL as Next.js hands it to a page. */
export type SearchParams = Record<string, string | string[] | undefined>;

export interface LineupFilters {
  /** Lineups of any of these types; none means all. */
  types: Lineup["grenadeType"][];
  side?: Lineup["side"];
  /** Lineups that have all of these tags. */
  tags: string[];
  /** Text in the title or the description. */
  q: string;
  /** Leaves out the lineups of other users. */
  mine: boolean;
  /** Leaves out what is not a favorite of the visitor. */
  favorites: boolean;
}

// The same limit as the backend (internal/lineups).
export const MAX_SEARCH_LENGTH = 100;

export const NO_FILTERS: LineupFilters = {
  types: [],
  tags: [],
  q: "",
  mine: false,
  favorites: false,
};

/** The filters of a URL. Anybody can edit a URL, so invalid values are ignored. */
export function parseFilters(params: SearchParams): LineupFilters {
  const all = (name: string) => [params[name] ?? []].flat();
  const types = all("type");
  const tags = all("tag").map((tag) => tag.trim().toLowerCase());
  const q = all("q").join(" ").replaceAll("\0", "").trim();
  return {
    types: valuesOf(GRENADE_TYPES).filter((type) => types.includes(type)),
    side: valuesOf(SIDES).find((side) => side === params.side),
    tags: [...new Set(tags)].filter((tag) => TAG.test(tag)).slice(0, MAX_TAGS),
    q: [...q].slice(0, MAX_SEARCH_LENGTH).join("").trim(),
    mine: params.mine === "1",
    favorites: params.favorites === "1",
  };
}

/** The query for a URL, with the question mark, or nothing without a filter. */
export function toQuery({
  types,
  side,
  tags,
  q,
  mine,
  favorites,
}: LineupFilters) {
  const params = new URLSearchParams([
    ...types.map((type) => ["type", type]),
    ...(side ? [["side", side]] : []),
    ...tags.map((tag) => ["tag", tag]),
    ...(q ? [["q", q]] : []),
    ...(mine ? [["mine", "1"]] : []),
    ...(favorites ? [["favorites", "1"]] : []),
  ]);
  return params.size > 0 ? `?${params}` : "";
}
