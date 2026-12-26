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
import { setSchema, type LineupSet, type SetValues } from "@/lib/sets/schema";

/**
 * Creates a set for one of the maps or, with a set given, changes its name and
 * description. The map of a set never changes.
 */
export function SetForm(
  props: { set: LineupSet } | { maps: { slug: string; name: string }[] },
) {
  const set = "set" in props ? props.set : undefined;
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<SetValues>({
    resolver: zodResolver(setSchema),
    defaultValues: {
      map: set?.map ?? "",
      name: set?.name ?? "",
      description: set?.description ?? "",
    },
  });

  async function onSubmit({ map, ...body }: SetValues) {
    setError(null);
    const outcome = await callApi(() =>
      set
        ? createApiClient().PUT("/sets/{id}", {
            params: { path: { id: set.id } },
            body,
          })
        : createApiClient().POST("/sets", { body: { map, ...body } }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    if (!set) {
      // Next.js keeps the page alive when it is left; the next new set starts empty.
      reset();
    }
    router.push(`/sets/${outcome.data?.id}`);
    router.refresh();
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        {"maps" in props && (
          <SelectField
            label="Map"
            error={errors.map}
            options={{
              "": "Choose a map",
              ...Object.fromEntries(props.maps.map((m) => [m.slug, m.name])),
            }}
            {...register("map")}
          />
        )}
        <TextField label="Name" error={errors.name} {...register("name")} />
        <TextareaField
          label="Description"
          error={errors.description}
          {...register("description")}
        />
        <Button type="submit" disabled={isSubmitting}>
          {set ? "Save changes" : "Create set"}
        </Button>
      </FieldGroup>
    </form>
  );
}
