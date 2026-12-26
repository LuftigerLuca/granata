"use client";

import { Star } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { LEARNING_STATUSES, valuesOf } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";

type Progress = NonNullable<Lineup["progress"]>;

/** How far the visitor is with a lineup, and the ways to change it. Nothing for a lineup shared by link. */
export function LineupProgress({ lineup }: { lineup: Lineup }) {
  return (
    lineup.progress && (
      <ProgressControls
        id={lineup.id}
        title={lineup.title}
        progress={lineup.progress}
      />
    )
  );
}

function ProgressControls({
  id,
  title,
  progress,
}: {
  id: string;
  title: string;
  progress: Progress;
}) {
  const router = useRouter();
  // Shows a change at once. What the server says later replaces it.
  const [current, setCurrent] = useState(progress);
  const [stored, setStored] = useState(progress);
  const [error, setError] = useState<string | null>(null);
  if (
    stored.status !== progress.status ||
    stored.favorite !== progress.favorite
  ) {
    setStored(progress);
    setCurrent(progress);
  }

  /** Sends only what changed, so that it cannot undo a change made elsewhere. */
  async function change(body: Partial<Progress>) {
    setError(null);
    setCurrent((before) => ({ ...before, ...body }));
    const outcome = await callApi(() =>
      createApiClient().PATCH("/lineups/{id}/progress", {
        params: { path: { id } },
        body,
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      setCurrent(stored);
      return;
    }
    router.refresh();
  }

  return (
    <div className="flex shrink-0 flex-col gap-2">
      <div className="flex items-center gap-1">
        <NativeSelect
          size="sm"
          aria-label={`Learning status of ${title}`}
          value={current.status}
          onChange={(event) =>
            change({ status: event.target.value as Progress["status"] })
          }
        >
          {valuesOf(LEARNING_STATUSES).map((status) => (
            <NativeSelectOption key={status} value={status}>
              {LEARNING_STATUSES[status]}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={`Favorite ${title}`}
          aria-pressed={current.favorite}
          onClick={() => change({ favorite: !current.favorite })}
        >
          <Star
            className={
              current.favorite ? "fill-primary text-primary" : undefined
            }
          />
        </Button>
      </div>
      <FormError message={error} />
    </div>
  );
}
