import type { Lineup } from "./schema";

/** Rounded far below what the game can tell apart, and never written as 1e-7. */
const toText = (value: number) => String(Number(value.toFixed(6)));

/** Loads the map on an own server and allows the commands that need cheats. */
export const prepareCommand = (map: Lineup["map"]) =>
  `map de_${map}; sv_cheats 1`;

/**
 * Puts the player on the throw position with the right view angles, or undefined when the
 * altitude is not known. `setpos` expects the feet, which is also what a demo contains.
 */
export function positionCommand({
  throw: { x, y, z },
  pitch,
  yaw,
}: Pick<Lineup, "throw" | "pitch" | "yaw">) {
  if (z === undefined) {
    return undefined;
  }
  const [position, angles] = [
    [x, y, z],
    [pitch, yaw],
  ].map((values) => values.map(toText).join(" "));
  return `setpos ${position}; setang ${angles}`;
}
