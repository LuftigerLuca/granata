import { useEffect, useEffectEvent, useState } from "react";

export const SPEEDS = [1, 2, 4];
/** The longest step in seconds. After a pause of the browser the playback goes on where it was. */
const MAX_STEP = 0.1;

export interface Playback {
  /** The seconds since the start of the phase; undefined while nothing is played. */
  time?: number;
  playing: boolean;
  speed: number;
  setSpeed: (speed: number) => void;
  /** Plays from a time of the phase, or goes on where it was. */
  play: (from?: number) => void;
  pause: () => void;
  /** Ends the playback, so that the whole phase is shown again. */
  stop: () => void;
  /** Starts the current phase over, e.g. because another one is shown. Does not start to play. */
  rewind: () => void;
}

/** A clock that runs through a phase. `onEnd` shows the next phase and says whether there is one. */
export function usePlayback(duration: number, onEnd: () => boolean): Playback {
  const [time, setTime] = useState<number>();
  const [playing, setPlaying] = useState(false);
  const [speed, setSpeed] = useState(1);

  const tick = useEffectEvent((seconds: number) => {
    // There always is a time while it plays.
    const next = time! + seconds * speed;
    if (next < duration) {
      setTime(next);
    } else if (onEnd()) {
      setTime(0);
    } else {
      setTime(duration);
      setPlaying(false);
    }
  });

  useEffect(() => {
    if (!playing) {
      return;
    }
    let last: number | undefined;
    let frame = requestAnimationFrame(function step(now) {
      tick(Math.min((now - (last ?? now)) / 1000, MAX_STEP));
      last = now;
      frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, [playing]);

  return {
    time,
    playing,
    speed,
    setSpeed,
    play: (from = time ?? 0) => {
      setTime(from);
      setPlaying(true);
    },
    pause: () => setPlaying(false),
    stop: () => {
      setTime(undefined);
      setPlaying(false);
    },
    rewind: () => setTime(playing ? 0 : undefined),
  };
}
