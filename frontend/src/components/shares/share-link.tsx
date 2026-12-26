"use client";

import { useRouter } from "next/navigation";
import { useState, useSyncExternalStore } from "react";
import { FormError } from "@/components/auth/form-error";
import { CopyField } from "@/components/copy-field";
import { Button } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

const neverChanges = () => () => {};

/** The address of this site, which only the browser knows. */
function useOrigin() {
  return useSyncExternalStore(
    neverChanges,
    () => window.location.origin,
    () => "",
  );
}

interface ShareLinkProps {
  kind: "lineups" | "sets";
  id: string;
  /** The token of the current link, or undefined without a link. */
  token?: string;
}

/** Lets the owner create, copy and revoke the link of a lineup or a set. */
export function ShareLink({ kind, id, token: stored }: ShareLinkProps) {
  const router = useRouter();
  const origin = useOrigin();
  const [token, setToken] = useState(stored);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const noun = kind === "sets" ? "set" : "lineup";
  const url = `${origin}/shared/${kind}/${token}`;

  async function change(method: "PUT" | "DELETE") {
    setError(null);
    setBusy(true);
    const options = { params: { path: { id } } };
    const outcome = await callApi<{ token?: string }>(() =>
      method === "PUT"
        ? createApiClient().PUT(`/${kind}/{id}/share`, options)
        : createApiClient().DELETE(`/${kind}/{id}/share`, options),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setToken(outcome.data?.token);
    router.refresh();
  }

  return (
    <section aria-label="Sharing" className="flex flex-col gap-3">
      <h2>Sharing</h2>
      <FormError message={error} />
      {token ? (
        <>
          <CopyField label="Link" noun="link" value={url}>
            Everybody with an account can copy this {noun} into their library
            with the link.
          </CopyField>
          <Button
            variant="outline"
            className="self-start"
            disabled={busy}
            onClick={() => change("DELETE")}
          >
            Stop sharing
          </Button>
        </>
      ) : (
        <>
          <p className="text-sm text-muted-foreground">
            This {noun} has no link. Everybody with an account can see it, but
            they need a link to copy it into their library.
          </p>
          <Button
            variant="outline"
            className="self-start"
            disabled={busy}
            onClick={() => change("PUT")}
          >
            Create link
          </Button>
        </>
      )}
    </section>
  );
}
