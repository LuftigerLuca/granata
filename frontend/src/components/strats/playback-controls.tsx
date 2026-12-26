"use client";

import { Pause, Play, Square } from "lucide-react";
import { FilterButton } from "@/components/lineups/lineup-filters";
import { SPEEDS, type Playback } from "@/components/strats/use-playback";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";

/** Plays the phases of a strat one after the other. */
export function PlaybackControls({
  playback,
  duration,
  onPlay,
}: {
  playback: Playback;
  /** The length of the shown phase in seconds. */
  duration: number;
  onPlay: () => void;
}) {
  const { time, playing, speed } = playback;
  return (
    <div
      role="group"
      aria-label="Playback"
      className="flex flex-wrap items-center gap-2"
    >
      {playing ? (
        <Button size="sm" onClick={playback.pause}>
          <Pause />
          Pause
        </Button>
      ) : (
        <Button size="sm" onClick={onPlay}>
          <Play />
          Play
        </Button>
      )}
      <Button
        size="sm"
        variant="outline"
        disabled={time === undefined}
        onClick={playback.stop}
      >
        <Square />
        Stop
      </Button>
      {SPEEDS.map((s) => (
        <FilterButton
          key={s}
          pressed={s === speed}
          onClick={() => playback.setSpeed(s)}
        >
          <span aria-hidden>{s}x</span>
          <span className="sr-only">{`Speed ${s}x`}</span>
        </FilterButton>
      ))}
      {time !== undefined && (
        <Progress
          aria-label="Progress of the phase"
          // It moves with every frame; a transition would start over each time and lag behind.
          className="min-w-32 flex-1 **:data-[slot=progress-indicator]:transition-none"
          value={(time / duration) * 100}
        />
      )}
    </div>
  );
}
