"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { FormError } from "@/components/auth/form-error";
import { LineupDetails } from "@/components/lineups/lineup-details";
import { RadarMap, type MapLayer } from "@/components/radar-map/radar-map";
import { Button } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  GRENADE_TYPES,
  REVIEW_GRADES,
  SIDES,
  valuesOf,
} from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";

type Grade = keyof typeof REVIEW_GRADES;

export interface PracticeCard {
  lineup: Lineup;
  map: { name: string; layers: MapLayer[] };
}

interface Result {
  lineup: Lineup;
  /** Missing when the visitor skipped the lineup. */
  grade?: Grade;
  dueOn?: string;
}

interface PracticeSessionProps {
  cards: readonly PracticeCard[];
  /** Whether more lineups are due than these. */
  hasMore: boolean;
}

/** Asks for one lineup after the other and sums the session up at the end. */
export function PracticeSession({ cards, hasMore }: PracticeSessionProps) {
  const router = useRouter();
  const [results, setResults] = useState<Result[]>([]);
  const [loading, startLoading] = useTransition();

  if (results.length === cards.length) {
    return (
      <Summary
        results={results}
        hasMore={hasMore}
        loading={loading}
        onContinue={() =>
          startLoading(() => {
            router.refresh();
            setResults([]);
          })
        }
      />
    );
  }
  const card = cards[results.length];
  return (
    <div className="flex w-full max-w-6xl flex-1 flex-col gap-4">
      <p className="text-center text-sm text-muted-foreground">
        Lineup {results.length + 1} of {cards.length}
      </p>
      <Flashcard
        key={card.lineup.id}
        card={card}
        onDone={(result) => setResults((before) => [...before, result])}
      />
    </div>
  );
}

/**
 * Moves the focus to a heading that appears. The button that was pressed is gone by
 * then, and this also scrolls to the start of the new content.
 */
const focusHeading = (heading: HTMLElement | null) => heading?.focus();

function Flashcard({
  card: { lineup, map },
  onDone,
}: {
  card: PracticeCard;
  onDone: (result: Result) => void;
}) {
  const [revealed, setRevealed] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function review(grade: Grade) {
    setError(null);
    setSaving(true);
    const outcome = await callApi(() =>
      createApiClient().POST("/lineups/{id}/reviews", {
        params: { path: { id: lineup.id } },
        body: { grade },
      }),
    );
    if (!outcome.ok) {
      setSaving(false);
      setError(outcome.message);
      return;
    }
    onDone({ lineup, grade, dueOn: outcome.data?.dueOn });
  }

  return (
    <>
      <div className="text-center">
        <h2
          key={String(revealed)}
          ref={focusHeading}
          tabIndex={-1}
          className="text-xl font-semibold break-words outline-none"
        >
          {lineup.title}
        </h2>
        <p className="text-sm text-muted-foreground">
          {map.name} · {GRENADE_TYPES[lineup.grenadeType]} ·{" "}
          {SIDES[lineup.side]}
        </p>
      </div>
      {revealed ? (
        <LineupDetails lineup={lineup} map={map} />
      ) : (
        <div className="mx-auto flex w-full max-w-2xl flex-col gap-4">
          <p className="text-center">
            The map shows the target. Where do you stand, and how do you throw?
          </p>
          <RadarMap
            layers={map.layers}
            label={`${map.name} radar`}
            initialLayer={lineup.targetLayer}
            markers={[
              {
                id: "target",
                label: "Target",
                kind: "target",
                position: lineup.target,
                layer: lineup.targetLayer,
              },
            ]}
          />
        </div>
      )}
      {/* Always in reach of the thumb, however long the solution is. */}
      <div className="sticky bottom-0 mt-auto border-t bg-background py-3">
        <div className="mx-auto flex max-w-2xl flex-col gap-2">
          <FormError message={error} />
          {error && (
            <Button variant="link" onClick={() => onDone({ lineup })}>
              Skip this lineup
            </Button>
          )}
          {revealed ? (
            <div
              role="group"
              aria-label="How well did you remember it?"
              className="grid grid-cols-4 gap-2"
            >
              {valuesOf(REVIEW_GRADES).map((grade) => (
                <Button
                  key={grade}
                  variant="outline"
                  className="h-11"
                  disabled={saving}
                  onClick={() => review(grade)}
                >
                  {REVIEW_GRADES[grade]}
                </Button>
              ))}
            </div>
          ) : (
            <Button className="h-11" onClick={() => setRevealed(true)}>
              Show solution
            </Button>
          )}
        </div>
      </div>
    </>
  );
}

function Summary({
  results,
  hasMore,
  loading,
  onContinue,
}: {
  results: Result[];
  hasMore: boolean;
  loading: boolean;
  onContinue: () => void;
}) {
  const reviewed = results.filter((result) => result.grade).length;
  return (
    <div className="flex w-full max-w-lg flex-col gap-6">
      <div className="text-center">
        <h2
          ref={focusHeading}
          tabIndex={-1}
          className="text-xl font-semibold outline-none"
        >
          Session complete
        </h2>
        <p className="text-muted-foreground">
          {reviewed === 1
            ? "You reviewed 1 lineup."
            : `You reviewed ${reviewed} lineups.`}
        </p>
      </div>
      <dl className="grid grid-cols-4 gap-2 text-center">
        {valuesOf(REVIEW_GRADES).map((grade) => (
          <div key={grade} className="flex flex-col-reverse">
            <dt className="text-sm text-muted-foreground">
              {REVIEW_GRADES[grade]}
            </dt>
            <dd className="text-2xl font-semibold">
              {results.filter((result) => result.grade === grade).length}
            </dd>
          </div>
        ))}
      </dl>
      <ul aria-label="Reviewed lineups" className="divide-y border-y">
        {results.map(({ lineup, grade, dueOn }) => (
          <li
            key={lineup.id}
            className="flex items-center justify-between gap-4 py-2"
          >
            <Link
              href={`/lineups/${lineup.id}`}
              className="min-w-0 font-medium break-words underline"
            >
              {lineup.title}
            </Link>
            <span className="shrink-0 text-right text-sm text-muted-foreground">
              {grade ? REVIEW_GRADES[grade] : "Skipped"}
              {dueOn && (
                <span className="block">Next on {formatDay(dueOn)}</span>
              )}
            </span>
          </li>
        ))}
      </ul>
      {hasMore && (
        <Button className="h-11" disabled={loading} onClick={onContinue}>
          Practice more
        </Button>
      )}
      <Link href="/" className="text-center text-sm underline">
        Back to the start page
      </Link>
    </div>
  );
}

/** A day of the API (UTC) without a shift to the time zone of the visitor. */
function formatDay(day: string) {
  return new Date(day).toLocaleDateString("en", {
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  });
}
