"use client";

import { X } from "lucide-react";
import {
  SelectField,
  TextareaField,
  TextField,
} from "@/components/lineups/fields";
import { FilterButton } from "@/components/lineups/lineup-filters";
import type { Tool } from "@/components/strats/tool";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  changeBomb,
  changeEnemy,
  changePhase,
  playerName,
  removeEnemy,
} from "@/lib/strats/plan";
import { MAX_ENEMIES, MAX_LENGTH, type StratPlan } from "@/lib/strats/schema";

interface PhasePanelProps {
  plan: StratPlan;
  /** The index of the phase. */
  phase: number;
  tool?: Tool;
  onTool: (tool: Tool) => void;
  onChange: (plan: StratPlan, key?: string) => void;
}

/** What concerns the whole team in a phase: its name, a note, the bomb and the enemies. */
export function PhasePanel({
  plan,
  phase: index,
  tool,
  onTool,
  onChange,
}: PhasePanelProps) {
  const phase = plan.phases[index];
  const { carrier, planted } = phase.bomb;

  return (
    <section aria-label="Phase" className="flex flex-col gap-4">
      <TextField
        label="Name of the phase"
        placeholder={`Phase ${index + 1}`}
        maxLength={MAX_LENGTH.phaseName}
        value={phase.name}
        onChange={(event) =>
          onChange(
            changePhase(plan, index, { name: event.target.value }),
            `phase name ${phase.id}`,
          )
        }
      />
      <TextareaField
        label="Note for the team"
        maxLength={MAX_LENGTH.phaseNote}
        value={phase.note}
        onChange={(event) =>
          onChange(
            changePhase(plan, index, { note: event.target.value }),
            `phase note ${phase.id}`,
          )
        }
      />
      <SelectField
        label="Bomb carrier"
        value={carrier === undefined ? "" : `slot ${carrier}`}
        options={{
          "": "Nobody",
          ...Object.fromEntries(
            plan.players.map((p) => [`slot ${p.slot}`, playerName(p)]),
          ),
        }}
        onChange={(event) =>
          onChange(
            changeBomb(plan, index, {
              carrier: plan.players.find(
                (p) => `slot ${p.slot}` === event.target.value,
              )?.slot,
            }),
          )
        }
      />
      <div role="group" aria-label="Bomb" className="flex flex-wrap gap-2">
        <FilterButton
          pressed={tool?.kind === "bomb"}
          onClick={() => onTool({ kind: "bomb" })}
        >
          {planted ? "Move the planted bomb" : "Plant the bomb"}
        </FilterButton>
        {planted && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() =>
              onChange(changeBomb(plan, index, { planted: undefined }))
            }
          >
            Remove the planted bomb
          </Button>
        )}
      </div>
      <div className="flex flex-col gap-3">
        <h3 className="font-semibold">Expected enemies</h3>
        {phase.enemies.length > 0 && (
          <ol className="flex flex-col gap-2">
            {phase.enemies.map((enemy, i) => (
              <li key={enemy.id} className="flex items-center gap-2">
                <span aria-hidden className="w-5 text-right text-sm">
                  {i + 1}.
                </span>
                <Input
                  aria-label={`Text of enemy ${i + 1}`}
                  placeholder="e.g. AWP on Window"
                  autoComplete="off"
                  maxLength={MAX_LENGTH.enemyText}
                  value={enemy.text}
                  onChange={(event) =>
                    onChange(
                      changeEnemy(plan, index, enemy.id, {
                        text: event.target.value,
                      }),
                      `enemy ${enemy.id}`,
                    )
                  }
                />
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Remove enemy ${i + 1}`}
                  onClick={() => onChange(removeEnemy(plan, index, enemy.id))}
                >
                  <X />
                </Button>
              </li>
            ))}
          </ol>
        )}
        <FilterButton
          pressed={tool?.kind === "enemy"}
          disabled={phase.enemies.length >= MAX_ENEMIES}
          onClick={() => onTool({ kind: "enemy" })}
        >
          Add an enemy
        </FilterButton>
      </div>
    </section>
  );
}
