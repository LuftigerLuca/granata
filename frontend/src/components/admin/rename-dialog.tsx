"use client";

import { useRouter } from "next/navigation";
import { useId, useState, type FormEvent } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import type { Outcome } from "@/lib/api/call";

interface RenameDialogProps {
  noun: "account" | "tag";
  name: string;
  description: string;
  /** What a name has to look like. The backend checks it. */
  hint: string;
  /** Merge is only true after the visitor agreed to put two tags together. */
  onRename: (name: string, merge: boolean) => Promise<Outcome<unknown>>;
}

/** Renames an account or a tag. A tag can take the name of another one, which merges both. */
export function RenameDialog({
  noun,
  name,
  description,
  hint,
  onRename,
}: RenameDialogProps) {
  const router = useRouter();
  const id = useId();
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState(name);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  /** Whether another tag has the name. */
  const [taken, setTaken] = useState(false);

  function change(next: string) {
    setValue(next);
    setError(null);
    setTaken(false);
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setBusy(true);
    const outcome = await onRename(value, taken);
    setBusy(false);
    if (outcome.ok) {
      setOpen(false);
      router.refresh();
    } else if (outcome.code === "tag_exists") {
      setTaken(true);
    } else {
      setError(outcome.message);
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        change(name);
        setOpen(next);
      }}
    >
      <DialogTrigger
        render={<Button variant="outline" aria-label={`Rename ${name}`} />}
      >
        Rename
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{`Rename this ${noun}`}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <form onSubmit={submit} className="flex flex-col gap-4">
          <FormError message={error} />
          <Field>
            <FieldLabel htmlFor={id}>New name</FieldLabel>
            <Input
              id={id}
              autoComplete="off"
              value={value}
              onChange={(event) => change(event.target.value)}
            />
            <FieldDescription>{hint}</FieldDescription>
          </Field>
          {taken && (
            <p role="alert" className="text-sm">
              There is already a tag with this name. If you merge them, all
              lineups with “{name}” get that tag, and “{name}” is gone. This
              cannot be undone.
            </p>
          )}
          <DialogFooter>
            <Button
              type="submit"
              variant={taken ? "destructive" : "default"}
              disabled={busy}
            >
              {taken ? "Merge" : "Rename"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
