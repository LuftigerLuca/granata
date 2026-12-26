"use client";

import { useRouter } from "next/navigation";
import { useId, useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { ConfirmAction } from "@/components/confirm-action";
import { Button } from "@/components/ui/button";
import { Field, FieldLabel } from "@/components/ui/field";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { LineupSet } from "@/lib/sets/schema";
import type { Team } from "@/lib/teams/schema";

interface SetTeamProps {
  set: LineupSet;
  /** The teams of the owner of the set. */
  teams: Team[];
}

/** Lets the owner give a set to one of their teams and take it back. */
export function SetTeam({ set, teams }: SetTeamProps) {
  const router = useRouter();
  const id = useId();
  const [chosen, setChosen] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const params = { path: { id: set.id } };
  const possible = teams.filter((team) => team.role !== "viewer");

  async function share() {
    setError(null);
    setBusy(true);
    const outcome = await callApi(() =>
      createApiClient().PUT("/sets/{id}/team", {
        params,
        body: { teamId: chosen },
      }),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.refresh();
  }

  return (
    <section aria-label="Team" className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold">Team</h2>
      {set.team ? (
        <>
          <p className="text-sm text-muted-foreground">
            {`“${set.team.name}” can see this set. Members who can edit can change it and add their own lineups.`}
          </p>
          <div>
            <ConfirmAction
              trigger="Take back"
              variant="outline"
              title="Take this set back?"
              description={`“${set.team.name}” cannot see the set anymore, and the lineups that other members added leave it.`}
              action="Take back"
              onConfirm={() =>
                callApi(() =>
                  createApiClient().DELETE("/sets/{id}/team", { params }),
                )
              }
              onDone={() => router.refresh()}
            />
          </div>
        </>
      ) : possible.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          You are in no team that you can share this set with.
        </p>
      ) : (
        <form
          className="flex flex-col gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            void share();
          }}
        >
          <FormError message={error} />
          <Field>
            <FieldLabel htmlFor={id}>Share with a team</FieldLabel>
            <div className="flex gap-2">
              <NativeSelect
                id={id}
                className="min-w-0 grow"
                value={chosen}
                onChange={(event) => setChosen(event.target.value)}
              >
                <NativeSelectOption value="">Choose a team</NativeSelectOption>
                {possible.map((team) => (
                  <NativeSelectOption key={team.id} value={team.id}>
                    {team.name}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              <Button type="submit" disabled={busy || chosen === ""}>
                Share
              </Button>
            </div>
          </Field>
        </form>
      )}
    </section>
  );
}
