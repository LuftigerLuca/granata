"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button, buttonVariants } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { cn } from "@/lib/utils";

interface CopyToLibraryProps {
  kind: "lineups" | "sets";
  token: string;
  /** The id in the visitor's library, if it is already there. */
  libraryId?: string;
}

/** Copies something shared into the visitor's library, or leads to what is there. */
export function CopyToLibrary({ kind, token, libraryId }: CopyToLibraryProps) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (libraryId) {
    return (
      <Link
        href={`/${kind}/${libraryId}`}
        className={cn(buttonVariants({ variant: "outline" }))}
      >
        Open in your library
      </Link>
    );
  }

  async function copy() {
    setError(null);
    setBusy(true);
    const outcome = await callApi(() =>
      createApiClient().POST(`/shared/${kind}/{token}/copy`, {
        params: { path: { token } },
      }),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.push(`/${kind}/${outcome.data!.id}`);
    // The shared page offers the copy from now on.
    router.refresh();
  }

  return (
    <div className="flex flex-col gap-2">
      <Button disabled={busy} onClick={copy}>
        Add to your library
      </Button>
      <FormError message={error} />
    </div>
  );
}
