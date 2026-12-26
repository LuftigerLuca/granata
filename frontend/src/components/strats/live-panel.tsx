"use client";

import { FormError } from "@/components/auth/form-error";
import { FilterButton } from "@/components/lineups/lineup-filters";
import type { Live } from "@/components/strats/use-live";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

interface LivePanelProps {
  live: Live;
  /** The name of the owner when it is somebody else, as in a strat. */
  owner?: string;
  /** The id of the phase that is shown here. */
  phase: string;
  /** Whether dragging on the map draws a line for everybody. */
  drawing: boolean;
  onDrawing: () => void;
  /** Whether this page goes along when the owner shows another phase. */
  following?: boolean;
  onFollowing?: () => void;
}

/** Starts, leads or follows the live session of a strat. */
export function LivePanel({
  live,
  owner,
  phase,
  drawing,
  onDrawing,
  following,
  onFollowing,
}: LivePanelProps) {
  const { session, lost, error } = live;

  if (!session) {
    return (
      <>
        {lost && <Lost />}
        {!owner && !lost && (
          <Button
            variant="outline"
            size="sm"
            className="self-start"
            onClick={() => live.present(phase, false)}
          >
            Present live
          </Button>
        )}
        <FormError message={error} />
      </>
    );
  }

  const { guestsDraw, viewers, sketches } = session;
  const removable = owner ? sketches.filter((s) => s.mine) : sketches;
  return (
    <section
      aria-label="Live session"
      className="flex flex-col gap-3 rounded-lg border bg-card px-4 py-3"
    >
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <Badge>Live</Badge>
        {owner && <span className="break-words">{owner} presents</span>}
        <span className="min-w-0 break-words text-muted-foreground">
          {viewers.length > 0
            ? `Watching: ${viewers.join(", ")}`
            : "Nobody is watching yet"}
        </span>
      </div>
      {lost && <Lost />}
      <div className="flex flex-wrap gap-2">
        {owner && (
          <FilterButton pressed={following === true} onClick={onFollowing}>
            Follow the phases
          </FilterButton>
        )}
        {(!owner || guestsDraw) && (
          <FilterButton pressed={drawing} onClick={onDrawing}>
            Draw for everybody
          </FilterButton>
        )}
        <Button
          variant="ghost"
          size="sm"
          disabled={removable.length === 0}
          onClick={() => live.clear()}
        >
          {owner ? "Remove my lines" : "Remove all lines"}
        </Button>
        {!owner && (
          <>
            <FilterButton
              pressed={guestsDraw}
              onClick={() => live.present(session.phase, !guestsDraw)}
            >
              Guests can draw
            </FilterButton>
            <Button variant="outline" size="sm" onClick={() => live.end()}>
              End the session
            </Button>
          </>
        )}
      </div>
      <FormError message={error} />
    </section>
  );
}

function Lost() {
  return (
    <p role="status" className="text-sm text-muted-foreground">
      The connection to the live session is interrupted. Trying again…
    </p>
  );
}
