"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { createApiClient } from "@/lib/api/client";
import { callApi } from "@/lib/api/call";
import { registerSchema, type RegisterValues } from "@/lib/auth/schemas";

export function RegisterForm() {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<RegisterValues>({ resolver: zodResolver(registerSchema) });

  async function onSubmit(values: RegisterValues) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().POST("/auth/register", { body: values }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.replace("/");
    router.refresh();
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        <Field data-invalid={!!errors.invitationCode}>
          <FieldLabel htmlFor="invitationCode">Invitation code</FieldLabel>
          <Input
            id="invitationCode"
            autoComplete="off"
            aria-invalid={!!errors.invitationCode}
            {...register("invitationCode")}
          />
          <FieldError errors={[errors.invitationCode]} />
        </Field>
        <Field data-invalid={!!errors.username}>
          <FieldLabel htmlFor="username">Username</FieldLabel>
          <Input
            id="username"
            autoComplete="username"
            aria-invalid={!!errors.username}
            {...register("username")}
          />
          <FieldError errors={[errors.username]} />
        </Field>
        <Field data-invalid={!!errors.password}>
          <FieldLabel htmlFor="password">Password</FieldLabel>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            aria-invalid={!!errors.password}
            {...register("password")}
          />
          <FieldDescription>At least 12 characters.</FieldDescription>
          <FieldError errors={[errors.password]} />
        </Field>
        <Button type="submit" disabled={isSubmitting}>
          Create account
        </Button>
      </FieldGroup>
    </form>
  );
}
