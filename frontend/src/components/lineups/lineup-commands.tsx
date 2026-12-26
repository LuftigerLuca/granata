import { CopyField } from "@/components/copy-field";
import { positionCommand, prepareCommand } from "@/lib/lineups/commands";
import type { Lineup } from "@/lib/lineups/schema";

interface LineupCommandsProps {
  lineup: Pick<Lineup, "map" | "throw" | "pitch" | "yaw">;
}

/** The console commands that lead to the throw position of a stored lineup in the game. */
export function LineupCommands({ lineup }: LineupCommandsProps) {
  const position = positionCommand(lineup);
  return (
    <section
      aria-label="Console commands"
      className="flex min-w-0 flex-col gap-3"
    >
      <h2>Take a screenshot in CS2</h2>
      <p className="text-sm text-muted-foreground">
        Load the map, join a team, then go to the throw position. Paste each
        command into the console of the game. They only work on your own server
        with cheats.
      </p>
      <CopyField
        label="Load the map"
        noun="command"
        value={prepareCommand(lineup.map)}
      />
      {position ? (
        <CopyField
          label="Go to the throw position"
          noun="command"
          value={position}
        >
          Uses the saved values. Save the lineup first when you changed them.
        </CopyField>
      ) : (
        <p className="text-sm">
          The command for the throw position needs its altitude. Enter Z of the
          throw position and save the lineup. In the game,{" "}
          <code>getpos_exact</code> prints it as the third number after setpos.
        </p>
      )}
    </section>
  );
}
