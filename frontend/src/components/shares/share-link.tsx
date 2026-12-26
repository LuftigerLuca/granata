"use client";

import { useRouter } from "next/navigation";
import { useId, useState, useSyncExternalStore } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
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
  /** The token of the current link, or undefined while it is private. */
  token?: string;
  /** Whether it is a set that a team can see. */
  inTeam?: boolean;
}

/** Lets the owner create, copy and revoke the link of a lineup or a set. */
export function ShareLink({
  kind,
  id,
  token: stored,
  inTeam = false,
}: ShareLinkProps) {
  const router = useRouter();
  const inputId = useId();
  const origin = useOrigin();
  const [token, setToken] = useState(stored);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const noun = kind === "sets" ? "set" : "lineup";
  const url = `${origin}/shared/${kind}/${token}`;

  async function change(method: "PUT" | "DELETE") {
    setError(null);
    setCopied(false);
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

  async function copy() {
    setError(null);
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
    } catch {
      // The clipboard needs HTTPS and the permission of the visitor.
      setError("The link could not be copied. Select it and copy it yourself.");
    }
  }

  return (
    <section aria-label="Sharing" className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">Sharing</h2>
      <FormError message={error} />
      {token ? (
        <>
          <Field>
            <FieldLabel htmlFor={inputId}>Link</FieldLabel>
            <div className="flex gap-2">
              <Input
                id={inputId}
                readOnly
                value={url}
                onFocus={(event) => event.target.select()}
              />
              <Button variant="outline" onClick={copy}>
                Copy
              </Button>
            </div>
            <FieldDescription>
              Everybody with an account can open this {noun} with the link.
              {inTeam && " It only shows your own lineups."}
            </FieldDescription>
          </Field>
          <p role="status" className="text-sm empty:hidden">
            {copied && "The link is copied."}
          </p>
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
            {inTeam
              ? "This set has no link. Only your team can see it."
              : kind === "sets"
                ? "This set is private. Only you can see it."
                : "This lineup has no link. Others only see it in a set that you share."}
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
