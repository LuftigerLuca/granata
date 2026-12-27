"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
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
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  resetPasswordSchema,
  type ResetPasswordValues,
} from "@/lib/auth/schemas";

/** Sets a new password with the token of the link, which is the part after the #. */
export function ResetPasswordForm() {
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<ResetPasswordValues>({
    resolver: zodResolver(resetPasswordSchema),
  });

  async function onSubmit({ password }: ResetPasswordValues) {
    setError(null);
    const token = window.location.hash.slice(1);
    const outcome = await callApi(() =>
      createApiClient().POST("/auth/reset-password", {
        body: { token, password },
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setDone(true);
  }

  if (done) {
    return (
      <p role="status">
        Your new password is set, and you are logged out everywhere.{" "}
        <Link href="/login" className="underline">
          Log in
        </Link>
      </p>
    );
  }
  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate>
      <FieldGroup>
        <FormError message={error} />
        <Field data-invalid={!!errors.password}>
          <FieldLabel htmlFor="password">New password</FieldLabel>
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
          Set password
        </Button>
      </FieldGroup>
    </form>
  );
}
