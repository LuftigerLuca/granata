"use client";

import { Button } from "@/components/ui/button";
import { phaseName } from "@/lib/strats/plan";
import type { StratPhase } from "@/lib/strats/schema";

/** The phases of a strat in order, to choose the one to show. */
export function PhaseList({
  phases,
  current,
  onChoose,
}: {
  phases: StratPhase[];
  /** The index of the shown phase. */
  current: number;
  onChoose: (index: number) => void;
}) {
  return (
    <ol aria-label="Phases" className="flex min-w-0 flex-wrap gap-2">
      {phases.map((phase, index) => (
        <li key={phase.id} className="min-w-0">
          <Button
            size="sm"
            variant={index === current ? "default" : "outline"}
            aria-current={index === current ? "step" : undefined}
            className="max-w-48"
            onClick={() => onChoose(index)}
          >
            <span className="truncate">
              {`${index + 1}. ${phaseName(phase, index)}`}
            </span>
          </Button>
        </li>
      ))}
    </ol>
  );
}
