"use client";

import { ArrowDown, ArrowUp, X } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useId, useState, useTransition } from "react";
import { FormError } from "@/components/auth/form-error";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { LineupProgress } from "@/components/lineups/lineup-progress";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import {
  NativeSelect,
  NativeSelectOptGroup,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { callApi, type Outcome } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { Lineup } from "@/lib/lineups/schema";
import { MAX_SET_LINEUPS } from "@/lib/sets/schema";

interface SetLineupsProps {
  setId: string;
  /** The lineups of the set in order. */
  lineups: Lineup[];
  /** The lineups of all users, to add from. */
  library: Lineup[];
  maps: { slug: string; name: string }[];
  /** Whether the visitor can change the set. */
  editable: boolean;
}

/** The lineups of a set, which its owner sorts, takes out and adds. Changes take effect right away. */
export function SetLineups({
  setId,
  lineups,
  library,
  maps,
  editable,
}: SetLineupsProps) {
  const router = useRouter();
  const id = useId();
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [refreshing, startRefresh] = useTransition();
  const [chosen, setChosen] = useState("");
  const busy = saving || refreshing;

  const available = library.filter((l) => !lineups.some((m) => m.id === l.id));
  // The chosen lineup may have been added in the meantime.
  const next = available.find((l) => l.id === chosen)?.id ?? "";
  const full = lineups.length >= MAX_SET_LINEUPS;

  /** Sends one change at a time; the new list comes from the server. */
  async function change(request: () => Promise<Outcome<unknown>>) {
    if (busy) {
      return;
    }
    setError(null);
    setSaving(true);
    const outcome = await request();
    setSaving(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    startRefresh(() => router.refresh());
  }

  const add = (lineupId: string) =>
    change(() =>
      callApi(() =>
        createApiClient().PUT("/sets/{id}/lineups/{lineupId}", {
          params: { path: { id: setId, lineupId } },
        }),
      ),
    );

  const remove = (lineupId: string) =>
    change(() =>
      callApi(() =>
        createApiClient().DELETE("/sets/{id}/lineups/{lineupId}", {
          params: { path: { id: setId, lineupId } },
        }),
      ),
    );

  function move(from: number, to: number) {
    const lineupIds = lineups.map((l) => l.id);
    lineupIds.splice(to, 0, ...lineupIds.splice(from, 1));
    return change(() =>
      callApi(() =>
        createApiClient().PUT("/sets/{id}/lineups", {
          params: { path: { id: setId } },
          body: { lineupIds },
        }),
      ),
    );
  }

  return (
    <section
      aria-label="Lineups"
      aria-busy={busy}
      className="flex flex-col gap-4"
    >
      <FormError message={error} />
      {lineups.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          There are no lineups in this set yet.
        </p>
      ) : (
        <ol className="grid gap-2">
          {lineups.map((lineup, index) => (
            <li
              key={lineup.id}
              className="flex items-center gap-1 rounded-lg border bg-card py-2 pr-2 pl-4"
            >
              <GrenadeIcon type={lineup.grenadeType} />
              <div className="min-w-0 grow px-2">
                <Link
                  href={`/lineups/${lineup.id}`}
                  className="font-medium break-words hover:underline"
                >
                  {lineup.title}
                </Link>
                <p className="text-sm text-muted-foreground">
                  {maps.find((map) => map.slug === lineup.map)?.name}
                  {lineup.owner && ` · by ${lineup.owner}`}
                </p>
                <LineupProgress lineup={lineup} />
              </div>
              {editable && (
                <>
                  {" "}
                  {/* Not disabled while busy, because that would take the focus away. */}
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={`Move ${lineup.title} up`}
                    disabled={index === 0}
                    onClick={() => move(index, index - 1)}
                  >
                    <ArrowUp />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={`Move ${lineup.title} down`}
                    disabled={index === lineups.length - 1}
                    onClick={() => move(index, index + 1)}
                  >
                    <ArrowDown />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={`Remove ${lineup.title} from the set`}
                    onClick={() => remove(lineup.id)}
                  >
                    <X />
                  </Button>
                </>
              )}
            </li>
          ))}
        </ol>
      )}
      {editable && (
        <form
          onSubmit={(event) => {
            event.preventDefault();
            void add(next);
          }}
        >
          <Field>
            <FieldLabel htmlFor={id}>Add a lineup</FieldLabel>
            <div className="flex gap-2">
              <NativeSelect
                id={id}
                className="min-w-0 grow"
                value={next}
                disabled={full || available.length === 0}
                onChange={(event) => setChosen(event.target.value)}
              >
                <NativeSelectOption value="">
                  Choose a lineup
                </NativeSelectOption>
                {maps.map((map) => {
                  const onMap = available.filter((l) => l.map === map.slug);
                  return (
                    onMap.length > 0 && (
                      <NativeSelectOptGroup key={map.slug} label={map.name}>
                        {onMap.map((lineup) => (
                          <NativeSelectOption key={lineup.id} value={lineup.id}>
                            {lineup.owner
                              ? `${lineup.title} (by ${lineup.owner})`
                              : lineup.title}
                          </NativeSelectOption>
                        ))}
                      </NativeSelectOptGroup>
                    )
                  );
                })}
              </NativeSelect>
              <Button type="submit" disabled={full || next === ""}>
                Add
              </Button>
            </div>
            {full && (
              <FieldDescription>
                {`A set can have ${MAX_SET_LINEUPS} lineups.`}
              </FieldDescription>
            )}
            {!full && available.length === 0 && (
              <FieldDescription>
                {library.length === 0
                  ? "There are no lineups yet. Create them on the page of a map."
                  : "All lineups are in this set."}
              </FieldDescription>
            )}
          </Field>
        </form>
      )}
    </section>
  );
}
