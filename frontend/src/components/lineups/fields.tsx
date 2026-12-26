import type { ComponentProps, ReactNode } from "react";
import { useId } from "react";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { valuesOf } from "@/lib/lineups/options";

interface FormFieldProps {
  label: string;
  error?: { message?: string };
  description?: ReactNode;
}

// The ids come from useId: Next.js keeps hidden pages in the DOM, so two forms
// can be in the document at the same time.

export function TextField({
  label,
  error,
  description,
  ...input
}: FormFieldProps & ComponentProps<typeof Input>) {
  const id = useId();
  return (
    <Field data-invalid={!!error}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Input id={id} autoComplete="off" aria-invalid={!!error} {...input} />
      {description && <FieldDescription>{description}</FieldDescription>}
      <FieldError errors={[error]} />
    </Field>
  );
}

export function TextareaField({
  label,
  error,
  ...textarea
}: Omit<FormFieldProps, "description"> & ComponentProps<typeof Textarea>) {
  const id = useId();
  return (
    <Field data-invalid={!!error}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Textarea id={id} aria-invalid={!!error} {...textarea} />
      <FieldError errors={[error]} />
    </Field>
  );
}

export function SelectField({
  label,
  error,
  options,
  ...select
}: Omit<FormFieldProps, "description"> & {
  /** The label of each value, in display order. */
  options: Record<string, string>;
} & ComponentProps<typeof NativeSelect>) {
  const id = useId();
  return (
    <Field data-invalid={!!error}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <NativeSelect
        id={id}
        className="w-full"
        aria-invalid={!!error}
        {...select}
      >
        {valuesOf(options).map((value) => (
          <NativeSelectOption key={value} value={value}>
            {options[value]}
          </NativeSelectOption>
        ))}
      </NativeSelect>
      <FieldError errors={[error]} />
    </Field>
  );
}
