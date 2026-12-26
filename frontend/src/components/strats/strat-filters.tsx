"use client";

import { useRouter } from "next/navigation";
import { useOptimistic, useTransition } from "react";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { SIDES, valuesOf } from "@/lib/lineups/options";
import { stratsPath, type StratFilters as Filters } from "@/lib/strats/filters";

/** The filters of the strats. They live in the URL, so a view can be reloaded and shared. */
export function StratFilters({
  filters,
  maps,
}: {
  filters: Filters;
  maps: { slug: string; name: string }[];
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  // Shows a change at once, and lets a quick second change build on the first.
  const [current, setCurrent] = useOptimistic(filters);

  function apply(next: Filters) {
    startTransition(() => {
      setCurrent(next);
      router.replace(stratsPath(next), { scroll: false });
    });
  }

  return (
    <section
      aria-label="Filters"
      aria-busy={pending}
      className="flex flex-wrap gap-2"
    >
      <NativeSelect
        aria-label="Only this map"
        value={current.map ?? ""}
        onChange={(event) =>
          apply({ ...current, map: event.target.value || undefined })
        }
      >
        <NativeSelectOption value="">All maps</NativeSelectOption>
        {maps.map(({ slug, name }) => (
          <NativeSelectOption key={slug} value={slug}>
            {name}
          </NativeSelectOption>
        ))}
      </NativeSelect>
      <NativeSelect
        aria-label="Only this side"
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
    </section>
  );
}
