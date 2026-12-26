/** The colors of the five slots. Whole class names, because Tailwind looks for them. */
const COLORS = [
  { fill: "fill-player-1", stroke: "stroke-player-1", bg: "bg-player-1" },
  { fill: "fill-player-2", stroke: "stroke-player-2", bg: "bg-player-2" },
  { fill: "fill-player-3", stroke: "stroke-player-3", bg: "bg-player-3" },
  { fill: "fill-player-4", stroke: "stroke-player-4", bg: "bg-player-4" },
  { fill: "fill-player-5", stroke: "stroke-player-5", bg: "bg-player-5" },
];

export const playerColor = (slot: number) => COLORS[slot - 1];

/** The number of a player in their color, as on the map, next to the name. */
export function PlayerBadge({ slot }: { slot: number }) {
  return (
    <span
      aria-hidden
      className={`flex size-5 shrink-0 items-center justify-center rounded-full text-xs font-bold text-black ${playerColor(slot).bg}`}
    >
      {slot}
    </span>
  );
}
