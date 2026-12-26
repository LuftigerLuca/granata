"use client";

import { useId, useState, type ReactNode } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

interface CopyFieldProps {
  label: string;
  value: string;
  /** What is copied, for the messages, such as "link". */
  noun: string;
  children?: ReactNode;
}

/** A text to copy with a button, or by hand when the browser does not allow that. */
export function CopyField({ label, value, noun, children }: CopyFieldProps) {
  const id = useId();
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function copy() {
    setError(null);
    setCopied(false);
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
    } catch {
      // The clipboard needs HTTPS and the permission of the visitor.
      setError(
        `The ${noun} could not be copied. Select it and copy it yourself.`,
      );
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <FormError message={error} />
      <Field>
        <FieldLabel htmlFor={id}>{label}</FieldLabel>
        <div className="flex gap-2">
          <Input
            id={id}
            // Belongs to no form, so that Enter does not send the one around it.
            form=""
            readOnly
            value={value}
            onFocus={(event) => event.target.select()}
          />
          <Button
            type="button"
            variant="outline"
            aria-label={`Copy: ${label}`}
            onClick={copy}
          >
            Copy
          </Button>
        </div>
        {children && <FieldDescription>{children}</FieldDescription>}
      </Field>
      <p role="status" className="text-sm empty:hidden">
        {copied && `The ${noun} is copied.`}
      </p>
    </div>
  );
}
