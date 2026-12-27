"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import { TextareaField, TextField } from "@/components/lineups/fields";
import { PhaseList } from "@/components/strats/phase-list";
import { PlayerBadge } from "@/components/strats/player-badge";
import { StratMap, type StratMapData } from "@/components/strats/strat-map";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  clock,
  parseCuts,
  proposeCuts,
  roundToStrat,
  type DemoRoundDetails,
} from "@/lib/demos/round-strat";
import { SIDES } from "@/lib/lineups/options";
import { playerName } from "@/lib/strats/plan";
import {
  MAX_PHASES,
  newStratSchema,
  type NewStratValues,
  type Strat,
} from "@/lib/strats/schema";

const textSchema = newStratSchema.pick({ name: true, description: true });
type Texts = Pick<NewStratValues, "name" | "description">;

/** Shows the strat that a round becomes, lets the visitor divide it into phases and creates it. */
export function RoundStratForm({
  map,
  details,
  side,
}: {
  map: StratMapData;
  details: DemoRoundDetails;
  side: Strat["side"];
}) {
  const { round } = details;
  const router = useRouter();
  const [cuts, setCuts] = useState(() => proposeCuts(round));
  /** What is in the fields of the cuts, which can be wrong while somebody types. */
  const [texts, setTexts] = useState(() => cuts.map(String));
  const [chosen, setChosen] = useState(0);
  const [slot, setSlot] = useState<number>();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<Texts>({
    resolver: zodResolver(textSchema),
    defaultValues: {
      name: `${map.name} ${SIDES[side]}, round ${round.number}`,
      description: "",
    },
  });

  const valid = parseCuts(texts, round.duration) !== null;
  const { plan, players, omissions } = roundToStrat(details, side, cuts);
  const index = Math.min(chosen, plan.phases.length - 1);

  function change(next: string[]) {
    setTexts(next);
    // The preview stays as it is until the times make sense again.
    setCuts(parseCuts(next, round.duration) ?? cuts);
  }

  /** The start and the end of a phase in full seconds. */
  const ends = [...cuts, Math.ceil(round.duration)];
  const middleOf = (phase: number) =>
    Math.floor(((ends[phase - 1] ?? 0) + ends[phase]) / 2);
  const canDivide =
    valid &&
    ends.length < MAX_PHASES &&
    middleOf(index) > (ends[index - 1] ?? 0);

  async function onSubmit(body: Texts) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().POST("/strats", {
        body: { ...body, map: map.slug, side, plan },
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.push(`/strats/${outcome.data?.id}/edit`);
    router.refresh();
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
      <section aria-label="Preview" className="flex min-w-0 flex-col gap-4">
        <PhaseList phases={plan.phases} current={index} onChoose={setChosen} />
        <StratMap
          map={map}
          plan={plan}
          phase={index}
          highlighted={slot}
          onSelect={(next) => setSlot(next === slot ? undefined : next)}
        />
      </section>
      <div className="flex min-w-0 flex-col gap-6">
        <section aria-label="Players" className="flex flex-col gap-2">
          <h2>Players</h2>
          <ul className="flex flex-col gap-1 text-sm">
            {players.map(({ slot, name }) => (
              <li key={slot.slot} className="flex items-center gap-2">
                <PlayerBadge slot={slot.slot} />
                <span className="min-w-0 break-words">
                  {playerName(slot)}: {name}
                </span>
              </li>
            ))}
          </ul>
          <p className="text-sm text-muted-foreground">
            Everybody can read a strat, so the names from the demo are not in
            it. You can name the players in the editor.
          </p>
        </section>
        <section aria-label="Division" className="flex flex-col gap-2">
          <h2>Phases</h2>
          <p className="text-sm text-muted-foreground">
            The round lasts {clock(round.duration)}
            {round.planted !== undefined &&
              ` and the bomb is planted after ${clock(round.planted)}`}
            . Set the second at which each phase ends.
          </p>
          <ul className="flex flex-col gap-2">
            {texts.map((text, i) => (
              // The fields have no identity besides their place.
              <li key={i} className="flex items-center gap-2 text-sm">
                <span className="w-16 shrink-0">Phase {i + 1}</span>
                <Input
                  aria-label={`End of phase ${i + 1} in seconds`}
                  aria-invalid={!valid}
                  inputMode="numeric"
                  autoComplete="off"
                  value={text}
                  onChange={(event) =>
                    change(texts.with(i, event.target.value.trim()))
                  }
                />
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Join phase ${i + 1} with the next one`}
                  onClick={() => change(texts.toSpliced(i, 1))}
                >
                  <Trash2 />
                </Button>
              </li>
            ))}
          </ul>
          {!valid && (
            <p role="alert" className="text-sm text-destructive">
              Every phase has to end after the one before and before the end of
              the round, at a full second.
            </p>
          )}
          <div>
            <Button
              variant="outline"
              size="sm"
              disabled={!canDivide}
              onClick={() =>
                change(texts.toSpliced(index, 0, String(middleOf(index))))
              }
            >
              Divide phase {index + 1}
            </Button>
          </div>
        </section>
        {omissions.length > 0 && (
          <section aria-label="Left out" className="flex flex-col gap-2">
            <h2>Does not fit</h2>
            <ul className="list-inside list-disc text-sm">
              {omissions.map((omission) => (
                <li key={omission} className="break-words">
                  {omission}
                </li>
              ))}
            </ul>
          </section>
        )}
        <form onSubmit={handleSubmit(onSubmit)} noValidate>
          <FieldGroup>
            <FormError message={error} />
            <TextField label="Name" error={errors.name} {...register("name")} />
            <TextareaField
              label="Description"
              error={errors.description}
              {...register("description")}
            />
            <Button type="submit" disabled={!valid || isSubmitting}>
              Create strat
            </Button>
          </FieldGroup>
        </form>
      </div>
    </div>
  );
}
