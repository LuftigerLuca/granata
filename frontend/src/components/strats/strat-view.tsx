"use client";

import { ArrowLeft, ArrowRight } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { FilterButton } from "@/components/lineups/lineup-filters";
import { PhaseList } from "@/components/strats/phase-list";
import { PlayerBadge } from "@/components/strats/player-badge";
import { StratMap, type StratMapData } from "@/components/strats/strat-map";
import { Button } from "@/components/ui/button";
import { GRENADE_TYPES } from "@/lib/lineups/options";
import { moveOf, phaseName, playerName } from "@/lib/strats/plan";
import type { StratPhase, StratPlan, StratPlayer } from "@/lib/strats/schema";

/** A strat to read: one phase at a time, for the whole team or for one player. */
export function StratView({
  map,
  plan,
}: {
  map: StratMapData;
  plan: StratPlan;
}) {
  const [index, setIndex] = useState(0);
  const [slot, setSlot] = useState<number>();
  const phase = plan.phases[index];
  const shown = plan.players.filter(
    (p) => slot === undefined || p.slot === slot,
  );
  const toggle = (chosen: number) =>
    setSlot(chosen === slot ? undefined : chosen);

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-start gap-2">
        <Button
          variant="outline"
          size="icon-sm"
          aria-label="Previous phase"
          disabled={index === 0}
          onClick={() => setIndex(index - 1)}
        >
          <ArrowLeft />
        </Button>
        <PhaseList phases={plan.phases} current={index} onChoose={setIndex} />
        <Button
          variant="outline"
          size="icon-sm"
          aria-label="Next phase"
          disabled={index === plan.phases.length - 1}
          onClick={() => setIndex(index + 1)}
        >
          <ArrowRight />
        </Button>
      </div>
      <div
        role="group"
        aria-label="Highlight a player"
        className="flex flex-wrap gap-2"
      >
        {plan.players.map((player) => (
          <FilterButton
            key={player.slot}
            pressed={player.slot === slot}
            onClick={() => toggle(player.slot)}
          >
            <PlayerBadge slot={player.slot} />
            {playerName(player)}
          </FilterButton>
        ))}
      </div>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <StratMap
          map={map}
          plan={plan}
          phase={index}
          highlighted={slot}
          onSelect={toggle}
        />
        <section
          aria-label="Phase"
          aria-live="polite"
          className="flex min-w-0 flex-col gap-4"
        >
          <h2 className="break-words">{phaseName(phase, index)}</h2>
          {phase.note && (
            <p className="break-words whitespace-pre-line">{phase.note}</p>
          )}
          <ul className="flex flex-col gap-3">
            {shown.map((player) => (
              <PlayerTasks key={player.slot} player={player} phase={phase} />
            ))}
          </ul>
          {phase.enemies.length > 0 && (
            <div className="flex flex-col gap-1">
              <h3 className="font-semibold">Expected enemies</h3>
              <ol className="list-inside list-decimal text-sm">
                {phase.enemies.map((enemy) => (
                  <li key={enemy.id} className="break-words">
                    {enemy.text || "Enemy"}
                  </li>
                ))}
              </ol>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}

function PlayerTasks({
  player,
  phase,
}: {
  player: StratPlayer;
  phase: StratPhase;
}) {
  const { note } = moveOf(phase, player.slot);
  const throws = phase.throws.filter((t) => t.slot === player.slot);
  return (
    <li className="flex flex-col gap-2 rounded-lg border bg-card px-4 py-3">
      <p className="flex items-center gap-2 font-medium">
        <PlayerBadge slot={player.slot} />
        <span className="min-w-0 break-words">{playerName(player)}</span>
        {phase.bomb.carrier === player.slot && (
          <span className="text-sm text-primary">has the bomb</span>
        )}
      </p>
      {note && (
        <p className="text-sm break-words whitespace-pre-line">{note}</p>
      )}
      {throws.length > 0 && (
        <ul className="flex flex-col gap-1 text-sm">
          {throws.map(({ id, grenadeType, lineupId, lineupTitle }) => (
            <li key={id} className="flex items-center gap-2">
              <GrenadeIcon type={grenadeType} />
              {lineupId ? (
                <Link
                  href={`/lineups/${lineupId}`}
                  className="min-w-0 break-words underline"
                >
                  {lineupTitle}
                </Link>
              ) : (
                GRENADE_TYPES[grenadeType]
              )}
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}
