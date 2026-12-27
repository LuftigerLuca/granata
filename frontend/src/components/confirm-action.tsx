"use client";

import { useState, type ReactNode } from "react";
import { FormError } from "@/components/auth/form-error";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import type { Outcome } from "@/lib/api/call";

interface ConfirmActionProps {
  /** The text of the button that opens the dialog. */
  trigger: string;
  /** A longer name of that button for screen readers, when the text is not enough. */
  triggerLabel?: string;
  variant?: "destructive" | "outline";
  title: string;
  description: string;
  /** The text of the button that does it. */
  action: string;
  onConfirm: () => Promise<Outcome<unknown>>;
  /** Called after it worked. */
  onDone: () => void;
  /** What there is to choose before confirming. */
  children?: ReactNode;
}

/** A button for something that cannot be undone, which asks first. */
export function ConfirmAction({
  trigger,
  triggerLabel,
  variant = "destructive",
  title,
  description,
  action,
  onConfirm,
  onDone,
  children,
}: ConfirmActionProps) {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    setError(null);
    setBusy(true);
    const outcome = await onConfirm();
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setOpen(false);
    onDone();
  }

  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger
        render={<Button variant={variant} aria-label={triggerLabel} />}
      >
        {trigger}
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        {children}
        <FormError message={error} />
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={busy}
            onClick={confirm}
          >
            {action}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
