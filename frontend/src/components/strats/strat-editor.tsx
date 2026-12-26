"use client";

import {
  ArrowLeft,
  ArrowRight,
  Plus,
  Redo2,
  Trash2,
  Undo2,
} from "lucide-react";
import { useRouter } from "next/navigation";
import type { KeyboardEvent } from "react";
import { useState, useSyncExternalStore } from "react";
import { TextareaField, TextField } from "@/components/lineups/fields";
import { FilterButton } from "@/components/lineups/lineup-filters";
import { LivePanel } from "@/components/strats/live-panel";
import { PhaseList } from "@/components/strats/phase-list";
import { PhasePanel } from "@/components/strats/phase-panel";
import { PlayerBadge, playerColor } from "@/components/strats/player-badge";
import { PlayerPanel } from "@/components/strats/player-panel";
import { StratMap, type StratMapData } from "@/components/strats/strat-map";
import { instruction, type Tool } from "@/components/strats/tool";
import { useLive } from "@/components/strats/use-live";
import { useLeaveGuard } from "@/components/strats/use-leave-guard";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import type { Lineup } from "@/lib/lineups/schema";
import { Autosave, type SaveState } from "@/lib/strats/autosave";
import {
  addStep,
  closeStep,
  redo,
  startHistory,
  undo,
  type History,
} from "@/lib/strats/history";
import {
  addEnemy,
  addPhase,
  addPlayer,
  addThrow,
  changeBomb,
  changeMove,
  drawPath,
  extendPath,
  movePhase,
  movePlace,
  pathOf,
  playerName,
  removePhase,
  yawTowards,
} from "@/lib/strats/plan";
import { createStratSaver } from "@/lib/strats/save";
import {
  MAX_LENGTH,
  MAX_PATH_POINTS,
  MAX_PHASES,
  MAX_PLAYERS,
  type Strat,
  type StratDraft,
  type StratPlan,
  type StratPoint,
} from "@/lib/strats/schema";

interface StratEditorProps {
  strat: Strat;
  plan: StratPlan;
  map: StratMapData;
  /** The lineups of all users on the map. */
  library: Lineup[];
}

const STATUS: Record<SaveState["status"], string> = {
  saved: "All changes saved",
  waiting: "Saving…",
  saving: "Saving…",
  failed: "Not saved",
  outdated: "Not saved",
};

/** Plans a strat phase by phase. Every change is saved on its own shortly after. */
export function StratEditor({
  strat,
  plan: stored,
  map,
  library,
}: StratEditorProps) {
  const router = useRouter();
  const [autosave] = useState(
    () => new Autosave(createStratSaver(strat.id, strat.version)),
  );
  const save = useSyncExternalStore(
    autosave.subscribe,
    autosave.getState,
    autosave.getState,
  );
  const leave = useLeaveGuard(autosave);
  const live = useLive(strat.id, strat.live);
  const { session } = live;

  const [history, setHistory] = useState<History<StratDraft>>(() =>
    startHistory({
      name: strat.name,
      description: strat.description,
      plan: stored,
    }),
  );
  const [chosenPhase, setChosenPhase] = useState(0);
  const [chosenSlot, setChosenSlot] = useState(1);
  const [chosenTool, setTool] = useState<Tool>();

  const draft = history.present;
  const { plan } = draft;
  // An undone step can take away what was chosen.
  const index = Math.min(chosenPhase, plan.phases.length - 1);
  const player =
    plan.players.find((p) => p.slot === chosenSlot) ?? plan.players[0];
  const forTeam = chosenTool?.kind === "enemy" || chosenTool?.kind === "bomb";
  const possible = chosenTool?.kind === "sketch" ? session : player || forTeam;
  const tool = possible ? chosenTool : undefined;

  function travel(next: History<StratDraft>) {
    setHistory(next);
    if (next.present !== draft) {
      autosave.change(next.present);
    }
  }
  const change = (part: Partial<StratDraft>, key?: string) =>
    travel(addStep(history, { ...draft, ...part }, key));
  const changePlan = (next: StratPlan, key?: string) =>
    change({ plan: next }, key);

  // Drawing goes on for another phase or player; anything else was meant for this one.
  const keepDrawing = () =>
    setTool(
      tool?.kind === "path" || tool?.kind === "sketch" ? tool : undefined,
    );

  function choosePhase(next: number, { phases }: StratPlan = plan) {
    setChosenPhase(next);
    if (session) {
      void live.present(phases[next].id, session.guestsDraw);
    }
    keepDrawing();
  }

  /** Changes which phases there are and shows one of them. */
  function changePhases(next: StratPlan, shown: number) {
    changePlan(next);
    choosePhase(shown, next);
  }

  function choosePlayer(slot: number) {
    setChosenSlot(slot);
    keepDrawing();
  }

  const toggleTool = (next: Tool) => {
    const same =
      tool?.kind === next.kind &&
      (tool.kind !== "throw" ||
        (next.kind === "throw" && tool.type === next.type));
    setTool(same ? undefined : next);
  };

  /** The color of the line that the tool draws, if it draws one. */
  const stroke =
    tool?.kind === "sketch"
      ? "stroke-sketch"
      : tool?.kind === "path" || tool?.kind === "extend"
        ? playerColor(player.slot).stroke
        : undefined;

  /** Uses the tool at a place on the map, or along a line. */
  function use(points: StratPoint[]) {
    const [at] = points;
    const slot = player?.slot;
    switch (tool?.kind) {
      case "sketch":
        // A click is no line.
        if (points.length > 1) {
          void live.sketch(plan.phases[index].id, points);
        }
        return;
      case "path":
        return changePlan(drawPath(plan, index, slot, points));
      case "extend":
        return changePlan(extendPath(plan, index, slot, points));
      case "view": {
        // The path can be gone by now, e.g. after an undo.
        const from = pathOf(plan, index, slot).at(-1);
        if (from) {
          changePlan(
            changeMove(plan, index, slot, { view: yawTowards(from, at) }),
          );
        }
        break;
      }
      case "enemy":
        changePlan(addEnemy(plan, index, at));
        break;
      case "bomb":
        changePlan(changeBomb(plan, index, { planted: at }));
        break;
      case "throw":
        if (!tool.from) {
          return setTool({ ...tool, from: at });
        }
        changePlan(
          addThrow(plan, index, {
            slot,
            grenadeType: tool.type,
            from: tool.from,
            to: at,
          }),
        );
        break;
      default:
        return;
    }
    setTool(undefined);
  }

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "Escape") {
      setTool(undefined);
      return;
    }
    // Text fields have their own way to undo.
    const typing = (event.target as Element).matches("input, textarea, select");
    if (typing || !(event.ctrlKey || event.metaKey)) {
      return;
    }
    const key = event.key.toLowerCase();
    if (key === "z" || key === "y") {
      event.preventDefault();
      travel(key === "y" || event.shiftKey ? redo(history) : undo(history));
    }
  }

  return (
    <div className="flex flex-col gap-4" onKeyDown={onKeyDown}>
      <div className="flex flex-wrap items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          disabled={history.past.length === 0}
          onClick={() => travel(undo(history))}
        >
          <Undo2 />
          Undo
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={history.future.length === 0}
          onClick={() => travel(redo(history))}
        >
          <Redo2 />
          Redo
        </Button>
        <p role="status" className="grow text-sm text-muted-foreground">
          {STATUS[save.status]}
        </p>
        <Button size="sm" onClick={() => leave(`/strats/${strat.id}`)}>
          Done
        </Button>
      </div>
      {save.message && (
        <Alert variant="destructive" role="alert">
          <AlertDescription className="flex flex-wrap items-center gap-3">
            {save.message}
            {save.status === "outdated" ? (
              <Button
                size="sm"
                variant="outline"
                onClick={() => router.refresh()}
              >
                Load the latest version and drop my changes
              </Button>
            ) : (
              <Button
                size="sm"
                variant="outline"
                onClick={() => autosave.flush()}
              >
                Try again
              </Button>
            )}
          </AlertDescription>
        </Alert>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <PhaseList
          phases={plan.phases}
          current={index}
          onChoose={(next) => choosePhase(next)}
        />
        <div role="group" aria-label="Change the phases" className="flex gap-1">
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Add a phase after this one"
            disabled={plan.phases.length >= MAX_PHASES}
            onClick={() => changePhases(addPhase(plan, index), index + 1)}
          >
            <Plus />
          </Button>
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Move this phase forward"
            disabled={index === 0}
            onClick={() =>
              changePhases(movePhase(plan, index, index - 1), index - 1)
            }
          >
            <ArrowLeft />
          </Button>
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Move this phase back"
            disabled={index === plan.phases.length - 1}
            onClick={() =>
              changePhases(movePhase(plan, index, index + 1), index + 1)
            }
          >
            <ArrowRight />
          </Button>
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Delete this phase"
            disabled={plan.phases.length === 1}
            onClick={() =>
              changePhases(removePhase(plan, index), Math.max(index - 1, 0))
            }
          >
            <Trash2 />
          </Button>
        </div>
      </div>
      <LivePanel
        live={live}
        phase={plan.phases[index].id}
        drawing={tool?.kind === "sketch"}
        onDrawing={() => toggleTool({ kind: "sketch" })}
      />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="flex min-w-0 flex-col gap-2 lg:sticky lg:top-4 lg:self-start">
          <p
            role="status"
            aria-label="What to do"
            className="min-h-10 text-sm text-muted-foreground"
          >
            {tool
              ? `${instruction(tool, player ? playerName(player) : "")} With the keyboard, use the arrow keys and Enter. Escape stops.`
              : "Choose a player and what they do. Enemies, the bomb and grenades without a lineup can be dragged."}
          </p>
          <StratMap
            map={map}
            plan={plan}
            phase={index}
            selected={player?.slot}
            onSelect={choosePlayer}
            onMove={(place, position) =>
              changePlan(
                movePlace(plan, index, place, position),
                `move ${JSON.stringify(place)}`,
              )
            }
            onDrop={() => setHistory(closeStep)}
            onMapClick={(position) => use([position])}
            placing={tool?.kind === "throw" ? `throw ${tool.type}` : tool?.kind}
            sketches={session?.sketches}
            drawing={
              stroke
                ? {
                    className: stroke,
                    maxPoints: MAX_PATH_POINTS,
                    onDraw: use,
                  }
                : undefined
            }
          />
        </div>
        <div className="flex min-w-0 flex-col gap-6">
          <div className="flex flex-col gap-3">
            <h2>Players</h2>
            <div
              role="group"
              aria-label="Choose a player"
              className="flex flex-wrap gap-2"
            >
              {plan.players.map((p) => (
                <FilterButton
                  key={p.slot}
                  pressed={p === player}
                  onClick={() => choosePlayer(p.slot)}
                >
                  <PlayerBadge slot={p.slot} />
                  {playerName(p)}
                </FilterButton>
              ))}
              {plan.players.length < MAX_PLAYERS && (
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => changePlan(addPlayer(plan))}
                >
                  <Plus />
                  Add a player
                </Button>
              )}
            </div>
            {player && (
              <PlayerPanel
                plan={plan}
                phase={index}
                player={player}
                side={strat.side}
                library={library}
                levels={map.layers.length > 1}
                tool={tool}
                onTool={toggleTool}
                onChange={changePlan}
              />
            )}
          </div>
          <div className="flex flex-col gap-3">
            <h2>Phase</h2>
            <PhasePanel
              plan={plan}
              phase={index}
              tool={tool}
              onTool={toggleTool}
              onChange={changePlan}
            />
          </div>
          <div className="flex flex-col gap-4">
            <h2>Strat</h2>
            <TextField
              label="Name of the strat"
              maxLength={MAX_LENGTH.name}
              value={draft.name}
              onChange={(event) => change({ name: event.target.value }, "name")}
            />
            <TextareaField
              label="Description"
              maxLength={MAX_LENGTH.description}
              value={draft.description}
              onChange={(event) =>
                change({ description: event.target.value }, "description")
              }
            />
          </div>
        </div>
      </div>
    </div>
  );
}
