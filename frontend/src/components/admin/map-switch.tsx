"use client";

import { useRouter } from "next/navigation";
import { ConfirmAction } from "@/components/confirm-action";
import type { PoolMap } from "@/lib/admin/queries";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

/** Takes a map in or out of the pool after a confirmation. */
export function MapSwitch({ map: { id, name, active } }: { map: PoolMap }) {
  const router = useRouter();
  const action = active ? "Deactivate" : "Activate";
  return (
    <ConfirmAction
      trigger={action}
      triggerLabel={`${action} ${name}`}
      variant="outline"
      title={`${action} ${name}?`}
      description={
        active
          ? "The map is hidden for everybody, with all lineups, sets and strats on it. Nothing is deleted."
          : "The map is back for everybody, with all lineups, sets and strats on it."
      }
      action={action}
      onConfirm={() =>
        callApi(() =>
          createApiClient().PUT("/admin/maps/{id}", {
            params: { path: { id } },
            body: { active: !active },
          }),
        )
      }
      onDone={() => router.refresh()}
    />
  );
}
