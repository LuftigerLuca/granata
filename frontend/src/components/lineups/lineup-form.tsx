"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import { useForm, useWatch } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import {
  SelectField,
  TextareaField,
  TextField,
} from "@/components/lineups/fields";
import {
  RadarMap,
  type MapLayer,
  type MapMarker,
  type MapPosition,
} from "@/components/radar-map/radar-map";
import { Button } from "@/components/ui/button";
import {
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  GRENADE_TYPES,
  SIDES,
  STRENGTHS,
  TECHNIQUES,
} from "@/lib/lineups/options";
import {
  emptyLineup,
  lineupSchema,
  toFormValues,
  toLineupInput,
  toPoint,
  type Lineup,
  type LineupFormValues,
  type LineupValues,
  type PositionName,
} from "@/lib/lineups/schema";

const POSITIONS: Record<PositionName, string> = {
  throw: "Throw position",
  target: "Target",
};
const POSITION_NAMES = ["throw", "target"] as const;

/** A tenth of a game unit is far below what a click on the radar can hit. */
const toText = (value: number) => String(Math.round(value * 10) / 10);

interface LineupFormProps {
  map: { slug: string; name: string; layers: MapLayer[] };
  /** The lineup to edit; without one the form creates a new lineup. */
  lineup?: Lineup;
  /** Shown below the map. */
  children?: ReactNode;
}

/** Creates or edits a lineup. Both positions can be set on the map or typed in. */
export function LineupForm({ map, lineup, children }: LineupFormProps) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [active, setActive] = useState<PositionName>("throw");
  const {
    register,
    handleSubmit,
    reset,
    setValue,
    control,
    formState: { errors, isSubmitting, isSubmitted },
  } = useForm<LineupFormValues, unknown, LineupValues>({
    resolver: zodResolver(lineupSchema),
    defaultValues: lineup
      ? toFormValues(lineup)
      : emptyLineup(map.layers[0].slug),
  });
  const [throwValue, targetValue] = useWatch({
    control,
    name: ["throw", "target"],
  });
  const positions = { throw: throwValue, target: targetValue };
  const points = { throw: toPoint(throwValue), target: toPoint(targetValue) };

  const markers = POSITION_NAMES.flatMap((name): MapMarker[] => {
    const point = points[name];
    return point
      ? [
          {
            id: name,
            label: POSITIONS[name],
            kind: name,
            position: point,
            layer: positions[name].layer,
          },
        ]
      : [];
  });

  function place(name: PositionName, { x, y, layer }: MapPosition) {
    const options = { shouldDirty: true, shouldValidate: isSubmitted };
    setValue(`${name}.x`, toText(x), options);
    setValue(`${name}.y`, toText(y), options);
    setValue(`${name}.layer`, layer, options);
    // The altitude belonged to the old spot.
    setValue(`${name}.z`, "", options);
  }

  function onMapClick(position: MapPosition) {
    place(active, position);
    if (active === "throw" && !points.target) {
      setActive("target");
    }
  }

  async function onSubmit(values: LineupValues) {
    setError(null);
    const body = toLineupInput(map.slug, values);
    const outcome = await callApi(() =>
      lineup
        ? createApiClient().PUT("/lineups/{id}", {
            params: { path: { id: lineup.id } },
            body,
          })
        : createApiClient().POST("/lineups", { body }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    if (!lineup) {
      // Next.js keeps the page alive when it is left; the next new lineup starts empty.
      reset();
      setActive("throw");
    }
    // A new lineup continues on its own page, where screenshots can be added.
    router.push(
      lineup ? `/lineups/${lineup.id}` : `/lineups/${outcome.data?.id}/edit`,
    );
    router.refresh();
  }

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      noValidate
      className="grid w-full max-w-6xl gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]"
    >
      <div className="flex flex-col gap-3">
        <div
          role="group"
          aria-label="A click on the map sets"
          className="flex flex-wrap gap-2"
        >
          {POSITION_NAMES.map((name) => (
            <Button
              key={name}
              type="button"
              variant={active === name ? "default" : "outline"}
              aria-pressed={active === name}
              onClick={() => setActive(name)}
            >
              {POSITIONS[name]}
            </Button>
          ))}
        </div>
        <RadarMap
          layers={map.layers}
          label={`${map.name} radar`}
          markers={markers}
          lines={
            points.throw && points.target
              ? [{ id: "throw", from: points.throw, to: points.target }]
              : []
          }
          selectedMarkerId={active}
          onMapClick={onMapClick}
          onMarkerClick={(marker) => setActive(marker.id as PositionName)}
          onMarkerMove={(marker, position) => {
            setActive(marker.id as PositionName);
            place(marker.id as PositionName, position);
          }}
        />
        <p className="text-sm text-muted-foreground">
          Click the map to set the selected position, drag a marker to move it.
        </p>
        {children}
      </div>

      <FieldGroup>
        <FormError message={error} />
        <TextField label="Title" error={errors.title} {...register("title")} />
        <div className="grid grid-cols-2 gap-4">
          <SelectField
            label="Grenade"
            options={GRENADE_TYPES}
            {...register("grenadeType")}
          />
          <SelectField label="Side" options={SIDES} {...register("side")} />
          <SelectField
            label="Technique"
            options={TECHNIQUES}
            {...register("technique")}
          />
          <SelectField
            label="Throw strength"
            options={STRENGTHS}
            {...register("strength")}
          />
        </div>
        {POSITION_NAMES.map((name) => (
          <FieldSet key={name}>
            <FieldLegend variant="label">{POSITIONS[name]}</FieldLegend>
            <div className="grid grid-cols-3 gap-2">
              <TextField
                label="X"
                aria-invalid={!!errors[name]?.x}
                {...register(`${name}.x`)}
              />
              <TextField
                label="Y"
                aria-invalid={!!errors[name]?.y}
                {...register(`${name}.y`)}
              />
              <TextField
                label="Z (optional)"
                aria-invalid={!!errors[name]?.z}
                {...register(`${name}.z`)}
              />
            </div>
            {map.layers.length > 1 && (
              <SelectField
                label="Level"
                options={Object.fromEntries(
                  map.layers.map((layer) => [layer.slug, layer.name]),
                )}
                {...register(`${name}.layer`)}
              />
            )}
            <FieldError
              errors={[
                errors[name]?.x ?? errors[name]?.y,
                errors[name]?.z,
              ].filter((e) => e !== undefined)}
            />
          </FieldSet>
        ))}
        <FieldSet>
          <FieldLegend variant="label">View angles</FieldLegend>
          <FieldDescription>
            In degrees, as the console command getpos prints them after setang.
          </FieldDescription>
          <div className="grid grid-cols-2 gap-4">
            <TextField
              label="Pitch"
              error={errors.pitch}
              {...register("pitch")}
            />
            <TextField label="Yaw" error={errors.yaw} {...register("yaw")} />
          </div>
        </FieldSet>
        <TextField
          label="Tags"
          description="Separated by commas, at most 10."
          error={errors.tags}
          {...register("tags")}
        />
        <TextareaField
          label="Description"
          error={errors.description}
          {...register("description")}
        />
        <Button type="submit" disabled={isSubmitting}>
          {lineup ? "Save changes" : "Create lineup"}
        </Button>
        {!lineup && (
          <FieldDescription>
            You can add screenshots in the next step.
          </FieldDescription>
        )}
      </FieldGroup>
    </form>
  );
}
