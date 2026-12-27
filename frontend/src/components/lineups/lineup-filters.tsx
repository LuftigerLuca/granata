"use client";

import { useRouter } from "next/navigation";
import type { ComponentProps } from "react";
import { useOptimistic, useState, useTransition } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import {
  MAX_SEARCH_LENGTH,
  NO_FILTERS,
  toQuery,
  type LineupFilters as Filters,
} from "@/lib/lineups/filters";
import { GRENADE_TYPES, SIDES, valuesOf } from "@/lib/lineups/options";

interface LineupFiltersProps {
  /** The page to filter; the filters become its query. */
  path: string;
  filters: Filters;
  /** The tags to choose from. */
  tags: string[];
  /** How many lineups match. */
  count: number;
}

/** The list with the value removed, or added if it was not there. */
export function toggle<T>(list: T[], value: T) {
  return list.includes(value)
    ? list.filter((v) => v !== value)
    : [...list, value];
}

/** The filters of the lineups. They live in the URL, so a view can be reloaded and shared. */
export function LineupFilters({
  path,
  filters,
  tags,
  count,
}: LineupFiltersProps) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  // Shows a change at once, and lets a quick second change build on the first.
  const [current, setCurrent] = useOptimistic(filters);
  const [text, setText] = useState(filters.q);
  const [searched, setSearched] = useState(filters.q);
  if (searched !== filters.q) {
    // The URL changed, e.g. with the back button or the reset.
    setSearched(filters.q);
    setText(filters.q);
  }

  function apply(next: Filters) {
    startTransition(() => {
      setCurrent(next);
      router.replace(`${path}${toQuery(next)}`, { scroll: false });
    });
  }

  // A tag from a shared URL may not be among the tags of this map.
  const offered = [...new Set([...tags, ...current.tags])].sort();

  return (
    <section
      aria-label="Filters"
      aria-busy={pending}
      className="flex w-full max-w-6xl flex-col gap-3"
    >
      <div className="flex flex-wrap items-center gap-2">
        <div
          role="group"
          aria-label="Grenade types"
          className="flex flex-wrap gap-2"
        >
          {valuesOf(GRENADE_TYPES).map((type) => (
            <FilterButton
              key={type}
              pressed={current.types.includes(type)}
              onClick={() =>
                apply({ ...current, types: toggle(current.types, type) })
              }
            >
              <GrenadeIcon type={type} />
              {GRENADE_TYPES[type]}
            </FilterButton>
          ))}
        </div>
        <NativeSelect
          aria-label="Side"
          value={current.side ?? ""}
          onChange={(event) =>
            apply({
              ...current,
              side: valuesOf(SIDES).find((s) => s === event.target.value),
            })
          }
        >
          <NativeSelectOption value="">Both sides</NativeSelectOption>
          {valuesOf(SIDES).map((side) => (
            <NativeSelectOption key={side} value={side}>
              {SIDES[side]}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <FilterButton
          pressed={current.mine}
          onClick={() => apply({ ...current, mine: !current.mine })}
        >
          Only mine
        </FilterButton>
        <FilterButton
          pressed={current.favorites}
          onClick={() => apply({ ...current, favorites: !current.favorites })}
        >
          Only favorites
        </FilterButton>
        <form
          role="search"
          className="flex min-w-0 grow gap-2 sm:max-w-xs"
          onSubmit={(event) => {
            event.preventDefault();
            apply({ ...current, q: text.trim() });
          }}
        >
          <Input
            type="search"
            aria-label="Search in title and description"
            placeholder="Title or description"
            maxLength={MAX_SEARCH_LENGTH}
            value={text}
            onChange={(event) => setText(event.target.value)}
          />
          <Button type="submit" variant="outline">
            Search
          </Button>
        </form>
      </div>
      {offered.length > 0 && (
        <div role="group" aria-label="Tags" className="flex flex-wrap gap-2">
          {offered.map((tag) => (
            <FilterButton
              key={tag}
              pressed={current.tags.includes(tag)}
              onClick={() =>
                apply({ ...current, tags: toggle(current.tags, tag) })
              }
            >
              {tag}
            </FilterButton>
          ))}
        </div>
      )}
      <div className="flex min-h-7 items-center gap-3 text-sm text-muted-foreground">
        <p role="status">{count === 1 ? "1 lineup" : `${count} lineups`}</p>
        {toQuery(current) !== "" && (
          <Button variant="ghost" size="sm" onClick={() => apply(NO_FILTERS)}>
            Reset filters
          </Button>
        )}
      </div>
    </section>
  );
}

export function FilterButton({
  pressed,
  ...props
}: { pressed: boolean } & ComponentProps<typeof Button>) {
  return (
    <Button
      size="sm"
      variant="outline"
      aria-pressed={pressed}
      className="aria-pressed:border-primary aria-pressed:bg-primary/15 dark:aria-pressed:border-primary dark:aria-pressed:bg-primary/15"
      {...props}
    />
  );
}
