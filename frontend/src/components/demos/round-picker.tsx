"use client";

import { useRouter } from "next/navigation";
import { useOptimistic, useTransition } from "react";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { clock, roundPath, type DemoRound } from "@/lib/demos/round-strat";
import { SIDES, valuesOf } from "@/lib/lineups/options";
import type { Strat } from "@/lib/strats/schema";

interface Choice {
  round: number;
  side: Strat["side"];
}

/** Chooses the round and the side. They live in the URL, so the page can be reloaded. */
export function RoundPicker({
  demo,
  rounds,
  chosen,
}: {
  demo: string;
  rounds: DemoRound[];
  chosen: Choice;
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  // Shows a change at once, and lets a quick second change build on the first.
  const [current, setCurrent] = useOptimistic(chosen);

  function apply(next: Choice) {
    startTransition(() => {
      setCurrent(next);
      router.replace(roundPath(demo, next), { scroll: false });
    });
  }

  return (
    <section
      aria-label="Round and side"
      aria-busy={pending}
      className="flex flex-wrap gap-2"
    >
      <NativeSelect
        aria-label="Round"
        value={current.round}
        onChange={(event) =>
          apply({ ...current, round: Number(event.target.value) })
        }
      >
        {rounds.map(({ number, duration, planted }) => (
          <NativeSelectOption key={number} value={number}>
            {`Round ${number} (${clock(duration)}${planted === undefined ? "" : ", bomb planted"})`}
          </NativeSelectOption>
        ))}
      </NativeSelect>
      <NativeSelect
        aria-label="Side"
        value={current.side}
        onChange={(event) =>
          apply({ ...current, side: event.target.value as Choice["side"] })
        }
      >
        {valuesOf(SIDES).map((side) => (
          <NativeSelectOption key={side} value={side}>
            {SIDES[side]}
          </NativeSelectOption>
        ))}
      </NativeSelect>
    </section>
  );
}
