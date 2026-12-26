"use client";

import { ExternalLink, X } from "lucide-react";
import Link from "next/link";
import { useId } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { TextareaField, TextField } from "@/components/lineups/fields";
import { FilterButton } from "@/components/lineups/lineup-filters";
import { LineupOptions } from "@/components/strats/lineup-options";
import type { Tool } from "@/components/strats/tool";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field, FieldLabel } from "@/components/ui/field";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { GRENADE_TYPES, valuesOf } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";
import {
  addThrow,
  changeMove,
  changeThrow,
  fromLineup,
  moveOf,
  pathOf,
  playerName,
  removePlayer,
  removeThrow,
  renamePlayer,
} from "@/lib/strats/plan";
import {
  MAX_LENGTH,
  MAX_PATH_POINTS,
  MAX_THROWS,
  type StratPlan,
  type StratPlayer,
} from "@/lib/strats/schema";

interface PlayerPanelProps {
  plan: StratPlan;
  /** The index of the phase. */
  phase: number;
  player: StratPlayer;
  side: Lineup["side"];
  /** The lineups on the map of the strat. */
  library: Lineup[];
  /** Whether the map has more than one level. */
  levels: boolean;
  tool?: Tool;
  /** Chooses a tool, or none if it is the one in use. */
  onTool: (tool: Tool) => void;
  /** Steps with the same key that follow each other are undone together. */
  onChange: (plan: StratPlan, key?: string) => void;
}

/** What one player does in a phase. */
export function PlayerPanel({
  plan,
  phase: index,
  player,
  side,
  library,
  levels,
  tool,
  onTool,
  onChange,
}: PlayerPanelProps) {
  const id = useId();
  const { slot } = player;
  const name = playerName(player);
  const phase = plan.phases[index];
  const move = moveOf(phase, slot);
  const throws = phase.throws.filter((t) => t.slot === slot);
  const full = throws.length >= MAX_THROWS;
  const key = `${phase.id} ${slot}`;

  /** The data of a lineup that was chosen in a select. */
  const chosen = (lineupId: string) => {
    const lineup = library.find((l) => l.id === lineupId);
    return lineup && fromLineup(lineup);
  };

  return (
    <section aria-label={name} className="flex flex-col gap-4">
      <TextField
        label="Name of the player"
        placeholder={`Player ${slot}`}
        maxLength={MAX_LENGTH.playerName}
        value={player.name}
        onChange={(event) =>
          onChange(renamePlayer(plan, slot, event.target.value), `name ${slot}`)
        }
      />
      <div
        role="group"
        aria-label="Path and view"
        className="flex flex-wrap gap-2"
      >
        <FilterButton
          pressed={tool?.kind === "path"}
          onClick={() => onTool({ kind: "path" })}
        >
          Draw path
        </FilterButton>
        {levels && move.path.length > 0 && (
          <FilterButton
            pressed={tool?.kind === "extend"}
            disabled={move.path.length >= MAX_PATH_POINTS}
            onClick={() => onTool({ kind: "extend" })}
          >
            Continue path
          </FilterButton>
        )}
        {move.path.length > 0 && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() =>
              onChange(changeMove(plan, index, slot, { path: [] }))
            }
          >
            Remove path
          </Button>
        )}
        <FilterButton
          pressed={tool?.kind === "view"}
          disabled={pathOf(plan, index, slot).length === 0}
          onClick={() => onTool({ kind: "view" })}
        >
          Set view
        </FilterButton>
        {move.view !== undefined && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() =>
              onChange(changeMove(plan, index, slot, { view: undefined }))
            }
          >
            Remove view
          </Button>
        )}
      </div>
      <TextareaField
        label="Task in this phase"
        maxLength={MAX_LENGTH.moveNote}
        value={move.note}
        onChange={(event) =>
          onChange(
            changeMove(plan, index, slot, { note: event.target.value }),
            `task ${key}`,
          )
        }
      />
      <div className="flex flex-col gap-3">
        <h3 className="font-semibold">Grenades</h3>
        {throws.length > 0 && (
          <ul className="flex flex-col gap-2">
            {throws.map((thrown, i) => {
              const { grenadeType, lineupId, lineupTitle } = thrown;
              return (
                <li key={thrown.id} className="flex items-center gap-2">
                  <GrenadeIcon type={grenadeType} />
                  <NativeSelect
                    size="sm"
                    aria-label={`Lineup of grenade ${i + 1}, ${GRENADE_TYPES[grenadeType]}`}
                    className="min-w-0 grow"
                    value={lineupId ?? ""}
                    onChange={(event) =>
                      onChange(
                        changeThrow(
                          plan,
                          index,
                          thrown.id,
                          chosen(event.target.value) ?? {
                            lineupId: undefined,
                            lineupTitle: undefined,
                          },
                        ),
                      )
                    }
                  >
                    <NativeSelectOption value="">
                      {`${GRENADE_TYPES[grenadeType]} without a lineup`}
                    </NativeSelectOption>
                    <LineupOptions
                      side={side}
                      lineups={library.filter(
                        (l) =>
                          l.grenadeType === grenadeType || l.id === lineupId,
                      )}
                    />
                  </NativeSelect>
                  {lineupId && (
                    // In a new tab, so that the editor stays as it is.
                    <Link
                      href={`/lineups/${lineupId}`}
                      target="_blank"
                      aria-label={`Open ${lineupTitle} in a new tab`}
                      className={buttonVariants({
                        variant: "ghost",
                        size: "icon-sm",
                      })}
                    >
                      <ExternalLink />
                    </Link>
                  )}
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Remove grenade ${i + 1}`}
                    onClick={() =>
                      onChange(removeThrow(plan, index, thrown.id))
                    }
                  >
                    <X />
                  </Button>
                </li>
              );
            })}
          </ul>
        )}
        <div
          role="group"
          aria-label="Add a grenade on the map"
          className="flex flex-wrap gap-2"
        >
          {valuesOf(GRENADE_TYPES).map((type) => (
            <FilterButton
              key={type}
              pressed={tool?.kind === "throw" && tool.type === type}
              disabled={full}
              onClick={() => onTool({ kind: "throw", type })}
            >
              <GrenadeIcon type={type} />
              {GRENADE_TYPES[type]}
            </FilterButton>
          ))}
        </div>
        <Field>
          <FieldLabel htmlFor={id}>Add a lineup</FieldLabel>
          <NativeSelect
            id={id}
            className="w-full"
            value=""
            disabled={full || library.length === 0}
            onChange={(event) => {
              const added = chosen(event.target.value);
              if (added) {
                onChange(addThrow(plan, index, { slot, ...added }));
              }
            }}
          >
            <NativeSelectOption value="">
              {library.length === 0
                ? "There are no lineups on this map yet"
                : "Choose a lineup"}
            </NativeSelectOption>
            <LineupOptions side={side} lineups={library} />
          </NativeSelect>
        </Field>
        {full && (
          <p className="text-sm text-muted-foreground">
            {`A player can throw ${MAX_THROWS} grenades in a phase.`}
          </p>
        )}
      </div>
      <Button
        variant="outline"
        size="sm"
        className="self-start"
        onClick={() => onChange(removePlayer(plan, slot))}
      >
        {`Remove ${name} from the strat`}
      </Button>
    </section>
  );
}
