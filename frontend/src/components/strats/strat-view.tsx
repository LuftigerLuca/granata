"use client";

import { ArrowLeft, ArrowRight } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { FilterButton } from "@/components/lineups/lineup-filters";
import { LivePanel } from "@/components/strats/live-panel";
import { PhaseDetails } from "@/components/strats/phase-details";
import { PhaseList } from "@/components/strats/phase-list";
import { PlaybackControls } from "@/components/strats/playback-controls";
import { PlayerBadge } from "@/components/strats/player-badge";
import { StratExport } from "@/components/strats/strat-export";
import { StratMap, type StratMapData } from "@/components/strats/strat-map";
import { useLive } from "@/components/strats/use-live";
import { usePlayback } from "@/components/strats/use-playback";
import { Button } from "@/components/ui/button";
import { phaseName, playerName } from "@/lib/strats/plan";
import { canPlay, momentAt, timelineOf } from "@/lib/strats/playback";
import { MAX_PATH_POINTS } from "@/lib/strats/schema";
import type { Strat, StratPlan } from "@/lib/strats/schema";

/** A strat to read: one phase at a time, for the whole team or for one player, alone or live. */
export function StratView({
  strat,
  map,
  plan,
}: {
  strat: Pick<Strat, "id" | "name" | "side" | "version" | "owner" | "live">;
  map: StratMapData;
  plan: StratPlan;
}) {
  const router = useRouter();
  const live = useLive(strat.id, strat.live);
  const { session } = live;
  // Only the owner presents, also when an admin can change the strat.
  const own = !strat.owner;
  // The id of a phase, because the strat can change while somebody reads it.
  const [chosen, setChosen] = useState(plan.phases[0].id);
  const [slot, setSlot] = useState<number>();
  const [following, setFollowing] = useState(true);
  const [sketching, setSketching] = useState(false);

  const index = Math.max(
    plan.phases.findIndex((p) => p.id === chosen),
    0,
  );
  const phase = plan.phases[index];
  const timeline = timelineOf(plan, index);
  const playback = usePlayback(timeline.duration, () => {
    const more = index < plan.phases.length - 1;
    if (more) {
      show(index + 1);
    }
    return more;
  });

  const follows = session !== undefined && !own && following;
  // The owner can show a phase that is not saved yet; then the last one stays.
  if (
    follows &&
    session.phase !== chosen &&
    plan.phases.some((p) => p.id === session.phase)
  ) {
    setChosen(session.phase);
    playback.stop();
  }

  const outdated = session !== undefined && session.version > strat.version;
  const newest = session?.version;
  useEffect(() => {
    if (outdated) {
      router.refresh();
    }
  }, [outdated, newest, router]);

  const canDraw = session && (own || session.guestsDraw);

  function show(next: number) {
    const { id } = plan.phases[next];
    setChosen(id);
    setFollowing(false);
    if (session && own) {
      void live.present(id, session.guestsDraw);
    }
  }

  function setIndex(next: number) {
    show(next);
    playback.rewind();
  }

  function play() {
    // At the end of the strat it starts over.
    const over = (playback.time ?? 0) >= timeline.duration;
    if (over) {
      show(0);
    }
    // Whoever plays the strat looks at it on their own.
    setFollowing(false);
    playback.play(over ? 0 : undefined);
  }

  const shown = plan.players.filter(
    (p) => slot === undefined || p.slot === slot,
  );
  const toggle = (chosen: number) =>
    setSlot(chosen === slot ? undefined : chosen);

  return (
    <div className="flex flex-col gap-4">
      <LivePanel
        live={live}
        owner={strat.owner}
        phase={phase.id}
        drawing={sketching}
        onDrawing={() => setSketching(!sketching)}
        following={following}
        onFollowing={() => setFollowing(!following)}
      />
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
      {canPlay(plan) && (
        <PlaybackControls
          playback={playback}
          duration={timeline.duration}
          onPlay={play}
        />
      )}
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
      <StratExport
        strat={strat}
        map={map}
        plan={plan}
        phase={index}
        highlighted={slot}
      />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <StratMap
          map={map}
          plan={plan}
          phase={index}
          highlighted={slot}
          onSelect={toggle}
          moment={
            playback.time === undefined
              ? undefined
              : momentAt(timeline, playback.time)
          }
          sketches={session?.sketches}
          drawing={
            canDraw && sketching
              ? {
                  className: "stroke-sketch",
                  maxPoints: MAX_PATH_POINTS,
                  onDraw: (points) => void live.sketch(phase.id, points),
                }
              : undefined
          }
        />
        <section
          aria-label="Phase"
          aria-live="polite"
          className="flex min-w-0 flex-col gap-4"
        >
          <h2 className="break-words">{phaseName(phase, index)}</h2>
          <PhaseDetails phase={phase} players={shown} />
        </section>
      </div>
    </div>
  );
}
