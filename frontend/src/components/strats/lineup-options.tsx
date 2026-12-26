import {
  NativeSelectOptGroup,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { GRENADE_TYPES, SIDES, valuesOf } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";

/** Lineups as options of a select, those for the side of the strat first. */
export function LineupOptions({
  lineups,
  side,
}: {
  lineups: Lineup[];
  side: Lineup["side"];
}) {
  return valuesOf(SIDES)
    .sort((a, b) => Number(b === side) - Number(a === side))
    .map((group) => ({
      group,
      members: lineups.filter((l) => l.side === group),
    }))
    .filter(({ members }) => members.length > 0)
    .map(({ group, members }) => (
      <NativeSelectOptGroup key={group} label={SIDES[group]}>
        {members.map(({ id, title, grenadeType, owner }) => (
          <NativeSelectOption key={id} value={id}>
            {`${title} (${GRENADE_TYPES[grenadeType]}${owner ? `, by ${owner}` : ""})`}
          </NativeSelectOption>
        ))}
      </NativeSelectOptGroup>
    ));
}
