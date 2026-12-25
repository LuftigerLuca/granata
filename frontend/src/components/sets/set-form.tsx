"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import { TextareaField, TextField } from "@/components/lineups/fields";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { setSchema, type LineupSet, type SetValues } from "@/lib/sets/schema";

/** Creates a set or, with one given, changes its name and description. */
export function SetForm({ set }: { set?: LineupSet }) {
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
      name: set?.name ?? "",
      description: set?.description ?? "",
    },
  });

  async function onSubmit(body: SetValues) {
    setError(null);
    const outcome = await callApi(() =>
      set
        ? createApiClient().PUT("/sets/{id}", {
            params: { path: { id: set.id } },
            body,
          })
        : createApiClient().POST("/sets", { body }),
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
