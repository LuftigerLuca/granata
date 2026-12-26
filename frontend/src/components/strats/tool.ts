import type { StratPoint, StratThrow } from "@/lib/strats/schema";

/** What the next click or stroke on the map does for the selected player and phase. */
export type Tool =
  | { kind: "path" | "extend" | "view" | "enemy" | "bomb" | "sketch" }
  | {
      kind: "throw";
      type: StratThrow["grenadeType"];
      /** Where it is thrown from, once that is picked. */
      from?: StratPoint;
    };

/** Says what to do with the chosen tool. */
export function instruction(tool: Tool, player: string) {
  switch (tool.kind) {
    case "path":
      return `Draw the path of ${player} on the map, or click where ${player} stands.`;
    case "extend":
      return `Draw how ${player} goes on from the end of the path. Switch the level first if needed.`;
    case "view":
      return `Click where ${player} looks.`;
    case "enemy":
      return "Click where you expect an enemy.";
    case "bomb":
      return "Click where the bomb is planted.";
    case "sketch":
      return "Draw a line that everybody in the live session sees.";
    case "throw":
      return tool.from
        ? "Click where the grenade lands."
        : `Click where ${player} throws from.`;
  }
}
