"use client";

import { RenameDialog } from "@/components/admin/rename-dialog";
import type { TagUsage } from "@/lib/admin/queries";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

/** Renames a tag on all lineups, or merges it into another one. */
export function RenameTag({ tag: { id, name } }: { tag: TagUsage }) {
  return (
    <RenameDialog
      noun="tag"
      name={name}
      description="The tag changes on all lineups that have it."
      hint="Up to 32 letters, digits, spaces, hyphens or underscores."
      onRename={(next, merge) =>
        callApi(() =>
          createApiClient().PUT("/admin/tags/{id}", {
            params: { path: { id } },
            body: { name: next, merge },
          }),
        )
      }
    />
  );
}
