"use client";

import { useRouter } from "next/navigation";
import { ConfirmAction } from "@/components/confirm-action";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { LineupSet } from "@/lib/sets/schema";

/** Deletes a set after a confirmation. */
export function DeleteSet({ set }: { set: LineupSet }) {
  const router = useRouter();
  return (
    <ConfirmAction
      trigger="Delete set"
      title="Delete this set?"
      description={`“${set.name}” is deleted for good. Its lineups stay.`}
      action="Delete"
      onConfirm={() =>
        callApi(() =>
          createApiClient().DELETE("/sets/{id}", {
            params: { path: { id: set.id } },
          }),
        )
      }
      onDone={() => {
        router.push("/sets");
        router.refresh();
      }}
    />
  );
}
