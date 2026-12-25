"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import { TextField } from "@/components/lineups/fields";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { teamSchema, type Team, type TeamValues } from "@/lib/teams/schema";

/** Creates a team or, with one given, renames it. */
export function TeamForm({ team }: { team?: Team }) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<TeamValues>({
    resolver: zodResolver(teamSchema),
    defaultValues: { name: team?.name ?? "" },
  });

  async function onSubmit(body: TeamValues) {
    setError(null);
    if (team) {
      const outcome = await callApi(() =>
        createApiClient().PUT("/teams/{id}", {
          params: { path: { id: team.id } },
          body,
        }),
      );
      if (!outcome.ok) {
        setError(outcome.message);
        return;
      }
    } else {
      const outcome = await callApi(() =>
        createApiClient().POST("/teams", { body }),
      );
      if (!outcome.ok) {
        setError(outcome.message);
        return;
      }
      // Next.js keeps the page alive when it is left; the next new team starts empty.
      reset();
      router.push(`/teams/${outcome.data?.id}`);
    }
    router.refresh();
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        <TextField
          label={team ? "Name of the team" : "Name"}
          error={errors.name}
          {...register("name")}
        />
        <Button type="submit" disabled={isSubmitting}>
          {team ? "Rename" : "Create team"}
        </Button>
      </FieldGroup>
    </form>
  );
}
