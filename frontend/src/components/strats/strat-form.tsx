"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import {
  SelectField,
  TextareaField,
  TextField,
} from "@/components/lineups/fields";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { SIDES } from "@/lib/lineups/options";
import { newStratSchema, type NewStratValues } from "@/lib/strats/schema";

/** Creates a strat for a side of a map and leads to its editor. */
export function StratForm({
  maps,
}: {
  maps: { slug: string; name: string }[];
}) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<NewStratValues>({
    resolver: zodResolver(newStratSchema),
    defaultValues: { map: "", side: "t", name: "", description: "" },
  });

  async function onSubmit(body: NewStratValues) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().POST("/strats", { body }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    // Next.js keeps the page alive when it is left; the next new strat starts empty.
    reset();
    router.push(`/strats/${outcome.data?.id}/edit`);
    router.refresh();
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        <SelectField
          label="Map"
          error={errors.map}
          options={{
            "": "Choose a map",
            ...Object.fromEntries(maps.map((m) => [m.slug, m.name])),
          }}
          {...register("map")}
        />
        <SelectField
          label="Side"
          error={errors.side}
          options={SIDES}
          {...register("side")}
        />
        <TextField label="Name" error={errors.name} {...register("name")} />
        <TextareaField
          label="Description"
          error={errors.description}
          {...register("description")}
        />
        <Button type="submit" disabled={isSubmitting}>
          Create strat
        </Button>
      </FieldGroup>
    </form>
  );
}
