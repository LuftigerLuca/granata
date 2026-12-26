"use client";

import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { createApiClient } from "@/lib/api/client";
import { callApi } from "@/lib/api/call";

interface Invitation {
  code: string;
  expiresAt: string;
}

export function InviteButton() {
  const [invitation, setInvitation] = useState<Invitation | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function createInvitation() {
    setError(null);
    const outcome = await callApi(() => createApiClient().POST("/invitations"));
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setInvitation(outcome.data ?? null);
  }

  return (
    <>
      <FormError message={error} />
      <Button variant="outline" onClick={createInvitation}>
        Create invitation
      </Button>
      {invitation && (
        <div className="flex flex-col gap-2">
          <Input
            readOnly
            aria-label="Invitation code"
            value={invitation.code}
          />
          <p className="text-sm text-muted-foreground">
            Valid until {invitation.expiresAt.slice(0, 10)}. It is shown only
            once.
          </p>
        </div>
      )}
    </>
  );
}
