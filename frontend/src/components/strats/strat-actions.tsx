"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { ConfirmAction } from "@/components/confirm-action";
import { Button } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

/** Deletes a strat after a confirmation. */
export function DeleteStrat({ id, name }: { id: string; name: string }) {
  const router = useRouter();
  return (
    <ConfirmAction
      trigger="Delete strat"
      title="Delete this strat?"
      description={`“${name}” is deleted for good. The lineups in it stay.`}
      action="Delete"
      onConfirm={() =>
        callApi(() =>
          createApiClient().DELETE("/strats/{id}", {
            params: { path: { id } },
          }),
        )
      }
      onDone={() => {
        router.push("/strats");
        router.refresh();
      }}
    />
  );
}

/** Copies the strat of somebody else and leads to the copy. */
export function CopyStrat({ id }: { id: string }) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function copy() {
    setError(null);
    setBusy(true);
    const outcome = await callApi(() =>
      createApiClient().POST("/strats/{id}/copy", { params: { path: { id } } }),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.push(`/strats/${outcome.data?.id}`);
    router.refresh();
  }

  return (
    <div className="flex flex-col gap-2">
      <Button disabled={busy} onClick={copy}>
        Copy to my strats
      </Button>
      <FormError message={error} />
    </div>
  );
}
