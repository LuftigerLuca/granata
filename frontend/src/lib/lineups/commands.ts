import type { Lineup } from "./schema";

/** Rounded far below what the game can tell apart, and never written as 1e-7. */
const toText = (value: number) => String(Number(value.toFixed(6)));

/** Loads the map on an own server and allows the commands that need cheats. */
export const prepareCommand = (map: Lineup["map"]) =>
  `map de_${map}; sv_cheats 1`;

/**
 * Prepares an own server for throwing again and again. The same for every lineup.
 *
 * The console cuts a line off at about 510 characters. The restart at the end makes the round
 * time and the money count. It also spawns the player again, which is why this uses the setting
 * `buddha` (damage never kills) and not `god`, which belongs to the player and may be lost then.
 */
export const SETUP_COMMAND = [
  "sv_cheats 1",
  "bot_kick",
  "bot_quota 0",
  "mp_freezetime 0",
  "mp_roundtime 60",
  "mp_roundtime_defuse 60",
  "mp_roundtime_hostage 60",
  "mp_buytime 9999",
  "mp_buy_anywhere 1",
  "mp_maxmoney 60000",
  "mp_startmoney 60000",
  "sv_infinite_ammo 1",
  "sv_grenade_trajectory_prac_trailtime 8",
  "sv_grenade_trajectory_prac_pipreview 1",
  "buddha 1",
  "mp_warmup_end",
  "mp_restartgame 1",
].join("; ");

/**
 * Puts the player on the throw position and leaves the aiming to them, or undefined when the
 * altitude is not known. `setpos` expects the feet, which is also what a demo contains.
 */
export function standCommand({ throw: { x, y, z } }: Pick<Lineup, "throw">) {
  return z === undefined
    ? undefined
    : `setpos ${[x, y, z].map(toText).join(" ")}`;
}

/** Like `standCommand`, but also sets the right view angles. */
export function positionCommand(
  lineup: Pick<Lineup, "throw" | "pitch" | "yaw">,
) {
  const stand = standCommand(lineup);
  const angles = [lineup.pitch, lineup.yaw].map(toText).join(" ");
  return stand && `${stand}; setang ${angles}`;
}
