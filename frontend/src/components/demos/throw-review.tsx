"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { FormError } from "@/components/auth/form-error";
import {
  SelectField,
  TextareaField,
  TextField,
} from "@/components/lineups/fields";
import { StatusOfThrow } from "@/components/demos/throw-status";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldLegend, FieldSet } from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  throwLabel,
  throwToFormValues,
  type DemoThrow,
} from "@/lib/demos/throws";
import { SIDES, STRENGTHS, TECHNIQUES } from "@/lib/lineups/options";
import {
  lineupSchema,
  toLineupInput,
  type LineupFormValues,
} from "@/lib/lineups/schema";

const reviewSchema = z.object({ lineups: z.array(lineupSchema) });

interface ThrowReviewProps {
  mapSlug: string;
  /** The picked throws, at least one. */
  throws: DemoThrow[];
  /** Earlier changes by the id of the throw. */
  drafts: Record<string, LineupFormValues>;
  /** Called with the changes so far. */
  onBack: (drafts: Record<string, LineupFormValues>) => void;
  onCreated: () => void;
}

/** The picked throws as forms, filled in from the demo, and the button that saves them all. */
export function ThrowReview({
  mapSlug,
  throws,
  drafts,
  onBack,
  onCreated,
}: ThrowReviewProps) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    getValues,
    formState: { errors, isSubmitting },
  } = useForm<
    z.input<typeof reviewSchema>,
    unknown,
    z.output<typeof reviewSchema>
  >({
    resolver: zodResolver(reviewSchema),
    defaultValues: {
      lineups: throws.map((t) => drafts[t.id] ?? throwToFormValues(t)),
    },
  });

  async function onSubmit({ lineups }: z.output<typeof reviewSchema>) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().POST("/lineups/batch", {
        body: lineups.map((values) => toLineupInput(mapSlug, values)),
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    onCreated();
    router.push(`/maps/${mapSlug}`);
    router.refresh();
  }

  function goBack() {
    const { lineups } = getValues();
    onBack(Object.fromEntries(throws.map((t, i) => [t.id, lineups[i]])));
  }

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      noValidate
      className="flex w-full max-w-3xl flex-col gap-6"
    >
      <p className="text-sm text-muted-foreground">
        The fields are filled in from the demo. Positions and angles come along
        as well; you can change them and add screenshots when you edit a saved
        lineup.
      </p>
      {throws.map((t, index) => {
        const name = `lineups.${index}` as const;
        const problems = errors.lineups?.[index];
        return (
          <FieldSet key={t.id} className="rounded-lg border p-4">
            <FieldLegend className="px-1 break-words">
              {throwLabel(t)}
            </FieldLegend>
            {t.match && (
              <Alert role="note">
                <AlertTitle>This lineup is probably in the library</AlertTitle>
                <AlertDescription>
                  <StatusOfThrow demoThrow={t} newTab />
                  You can still create it.
                </AlertDescription>
              </Alert>
            )}
            <TextField
              label="Title"
              error={problems?.title}
              {...register(`${name}.title`)}
            />
            <div className="grid gap-4 sm:grid-cols-3">
              <SelectField
                label="Side"
                options={SIDES}
                {...register(`${name}.side`)}
              />
              <SelectField
                label="Technique"
                options={TECHNIQUES}
                {...register(`${name}.technique`)}
              />
              <SelectField
                label="Throw strength"
                options={STRENGTHS}
                {...register(`${name}.strength`)}
              />
            </div>
            <TextField
              label="Tags"
              description="Separated by commas, at most 10."
              error={problems?.tags}
              {...register(`${name}.tags`)}
            />
            <TextareaField
              label="Description"
              error={problems?.description}
              {...register(`${name}.description`)}
            />
          </FieldSet>
        );
      })}
      <FormError message={error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={isSubmitting}>
          {throws.length === 1
            ? "Create 1 lineup"
            : `Create ${throws.length} lineups`}
        </Button>
        <Button
          type="button"
          variant="outline"
          disabled={isSubmitting}
          onClick={goBack}
        >
          Back to the throws
        </Button>
      </div>
    </form>
  );
}
