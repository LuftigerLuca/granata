"use client";

import { useRouter } from "next/navigation";
import { ConfirmAction } from "@/components/confirm-action";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

interface DeleteButtonProps {
  path: "/admin/invitations/{id}" | "/admin/demos/{id}" | "/admin/tags/{id}";
  id: string;
  trigger: "Delete" | "Revoke";
  triggerLabel: string;
  title: string;
  description: string;
}

/** Deletes an entry of an admin list after a confirmation. */
export function DeleteButton({ path, id, ...texts }: DeleteButtonProps) {
  const router = useRouter();
  return (
    <ConfirmAction
      {...texts}
      action={texts.trigger}
      onConfirm={() =>
        callApi(() =>
          createApiClient().DELETE(path, { params: { path: { id } } }),
        )
      }
      onDone={() => router.refresh()}
    />
  );
}
