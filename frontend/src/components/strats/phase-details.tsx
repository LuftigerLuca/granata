import Link from "next/link";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { PlayerBadge } from "@/components/strats/player-badge";
import { GRENADE_TYPES } from "@/lib/lineups/options";
import { moveOf, playerName } from "@/lib/strats/plan";
import type { StratPhase, StratPlayer } from "@/lib/strats/schema";
import { cn } from "@/lib/utils";

/** The texts of a phase: its note, what the players do, and the expected enemies. */
export function PhaseDetails({
  phase,
  players,
  className,
}: {
  phase: StratPhase;
  /** The players whose tasks are shown. */
  players: StratPlayer[];
  /** For the list of the players. */
  className?: string;
}) {
  return (
    <>
      {phase.note && (
        <p className="break-words whitespace-pre-line">{phase.note}</p>
      )}
      <ul className={cn("flex flex-col gap-3", className)}>
        {players.map((player) => (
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
    </>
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
    <li className="flex break-inside-avoid flex-col gap-2 rounded-lg border bg-card px-4 py-3">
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
