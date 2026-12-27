import { ChevronDown } from "lucide-react";
import Link from "next/link";
import { CopyField } from "@/components/copy-field";
import { buttonVariants } from "@/components/ui/button";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import {
  positionCommand,
  prepareCommand,
  SETUP_COMMAND,
  standCommand,
} from "@/lib/lineups/commands";
import type { Lineup } from "@/lib/lineups/schema";
import { cn } from "@/lib/utils";

interface LineupPracticeProps {
  lineup: Pick<Lineup, "id" | "editable" | "map" | "throw" | "pitch" | "yaw">;
}

/** The console commands to practice a lineup in the game, closed until somebody wants them. */
export function LineupPractice({ lineup }: LineupPracticeProps) {
  const stand = standCommand(lineup);
  const solution = positionCommand(lineup);
  return (
    <Collapsible className="flex w-full max-w-6xl min-w-0 flex-col gap-3">
      <h2>
        <CollapsibleTrigger
          className={cn(
            buttonVariants({ variant: "outline" }),
            "group/practice",
          )}
        >
          Practice in CS2
          <ChevronDown
            aria-hidden="true"
            className="transition-transform group-aria-expanded/practice:rotate-180"
          />
        </CollapsibleTrigger>
      </h2>
      <CollapsibleContent className="flex flex-col gap-4">
        <p className="text-sm text-muted-foreground">
          Load the map, join a team, run the practice setup, then go to the
          throw position. Paste each command into the console of the game. They
          only work on your own server with cheats.
        </p>
        <CopyField
          label="Load the map"
          noun="command"
          value={prepareCommand(lineup.map)}
        />
        <CopyField label="Practice setup" noun="command" value={SETUP_COMMAND}>
          Restarts the round without bots and freeze time. You have endless
          grenades, can buy everywhere, see the path and the landing point of a
          grenade, and cannot die.
        </CopyField>
        {stand && solution ? (
          <>
            <CopyField
              label="Go to the throw position and aim yourself"
              noun="command"
              value={stand}
            />
            <CopyField
              label="Go to the throw position with the right aim"
              noun="command"
              value={solution}
            >
              This is the solution: you only have to throw.
            </CopyField>
          </>
        ) : (
          <p className="text-sm">
            The commands for the throw position are missing, because its
            altitude (Z) is not known.
            {lineup.editable && (
              <>
                {" "}
                <Link href={`/lineups/${lineup.id}/edit`} className="underline">
                  Edit the lineup
                </Link>{" "}
                to add it.
              </>
            )}
          </p>
        )}
      </CollapsibleContent>
    </Collapsible>
  );
}
