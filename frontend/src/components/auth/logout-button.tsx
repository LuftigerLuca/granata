"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { createApiClient } from "@/lib/api/client";
import { callApi } from "@/lib/api/call";

export function LogoutButton() {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);

  async function logout() {
    setError(null);
    const outcome = await callApi(() => createApiClient().POST("/auth/logout"));
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.replace("/login");
    router.refresh();
  }

  return (
    <>
      <FormError message={error} />
      <Button variant="outline" onClick={logout}>
        Log out
      </Button>
    </>
  );
}
