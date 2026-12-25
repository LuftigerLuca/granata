"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import { SelectField, TextField } from "@/components/lineups/fields";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  MEMBER_ROLES,
  memberSchema,
  type MemberValues,
} from "@/lib/teams/schema";

/** Adds a user to a team by name. */
export function AddMember({ teamId }: { teamId: string }) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<MemberValues>({
    resolver: zodResolver(memberSchema),
    defaultValues: { username: "", role: "viewer" },
  });

  async function onSubmit(body: MemberValues) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().POST("/teams/{id}/members", {
        params: { path: { id: teamId } },
        body,
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    reset();
    router.refresh();
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        <TextField
          label="Username"
          error={errors.username}
          {...register("username")}
        />
        <SelectField
          label="Role"
          options={MEMBER_ROLES}
          {...register("role")}
        />
        <Button type="submit" disabled={isSubmitting}>
          Add member
        </Button>
      </FieldGroup>
    </form>
  );
}
