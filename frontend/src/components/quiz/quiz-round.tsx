"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { FormError } from "@/components/auth/form-error";
import { SideName } from "@/components/lineups/side-name";
import {
  RadarMap,
  type MapLayer,
  type MapMarker,
  type MapPosition,
} from "@/components/radar-map/radar-map";
import { Button } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { focusHeading } from "@/lib/focus";
import { GRENADE_TYPES, valuesOf } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";
import { GRADES, rateGuess, RATINGS, type Score } from "@/lib/quiz/score";

export interface QuizQuestion {
  lineup: Lineup;
  map: { name: string; layers: MapLayer[] };
}

interface Result {
  lineup: Lineup;
  score: Score;
}

/** Asks for the throw position of one lineup after the other and sums the round up at the end. */
export function QuizRound({
  questions,
}: {
  questions: readonly QuizQuestion[];
}) {
  const router = useRouter();
  const [results, setResults] = useState<Result[]>([]);
  const [loading, startLoading] = useTransition();

  if (results.length === questions.length) {
    return (
      <Summary
        results={results}
        loading={loading}
        onAgain={() =>
          startLoading(() => {
            router.refresh();
            setResults([]);
          })
        }
      />
    );
  }
  const question = questions[results.length];
  return (
    <div className="flex w-full max-w-2xl flex-1 flex-col gap-4">
      <p className="text-center text-sm text-muted-foreground">
        Question {results.length + 1} of {questions.length}
      </p>
      <Question
        key={question.lineup.id}
        question={question}
        onDone={(score) =>
          setResults((before) => [
            ...before,
            { lineup: question.lineup, score },
          ])
        }
      />
    </div>
  );
}

function Question({
  question: { lineup, map },
  onDone,
}: {
  question: QuizQuestion;
  onDone: (score: Score) => void;
}) {
  const [guess, setGuess] = useState<MapPosition | null>(null);
  const [checked, setChecked] = useState(false);
  const solution =
    guess && checked ? { guess, score: rateGuess(guess, lineup) } : null;

  const markers: MapMarker[] = [
    {
      id: "target",
      label: "Target",
      kind: "target",
      position: lineup.target,
      layer: lineup.targetLayer,
    },
  ];
  if (solution) {
    markers.push({
      id: "throw",
      label: "Throw position",
      kind: "throw",
      position: lineup.throw,
      layer: lineup.throwLayer,
    });
  }
  if (guess) {
    markers.push({
      id: "guess",
      label: "Your guess",
      kind: "guess",
      position: { x: guess.x, y: guess.y },
      layer: guess.layer,
    });
  }

  return (
    <>
      <div className="text-center">
        <h2
          key={String(checked)}
          ref={focusHeading}
          tabIndex={-1}
          className="normal-case break-words outline-none"
        >
          {lineup.title}
        </h2>
        <p className="text-sm text-muted-foreground">
          {map.name} · {GRENADE_TYPES[lineup.grenadeType]} ·{" "}
          <SideName side={lineup.side} />
        </p>
      </div>
      {solution ? (
        <div className="text-center">
          <p className="font-medium">{describe(solution.score)}</p>
          <p className="text-sm text-muted-foreground">
            The white dot is your guess, the line leads to the throw position.
            The ring is the target.
          </p>
        </div>
      ) : (
        <p className="text-center">
          The ring is the target. Tap the map where you stand to throw.
        </p>
      )}
      {solution ? (
        <RadarMap
          key="solution"
          layers={map.layers}
          label={`${map.name} radar`}
          initialLayer={lineup.throwLayer}
          markers={markers}
          lines={[{ id: "deviation", from: solution.guess, to: lineup.throw }]}
        />
      ) : (
        <RadarMap
          key="question"
          layers={map.layers}
          label={`${map.name} radar`}
          initialLayer={lineup.targetLayer}
          markers={markers}
          onMapClick={setGuess}
        />
      )}
      <div className="sticky bottom-0 mt-auto border-t bg-background py-3">
        {solution ? (
          <Button
            className="h-11 w-full"
            onClick={() => onDone(solution.score)}
          >
            Next
          </Button>
        ) : (
          <Button
            className="h-11 w-full"
            disabled={!guess}
            onClick={() => setChecked(true)}
          >
            Check
          </Button>
        )}
      </div>
    </>
  );
}

/** The rating with the distance, e.g. "Close, 7 m away". */
function describe({ rating, meters, sameLevel }: Score) {
  return sameLevel
    ? `${RATINGS[rating]}, ${Math.round(meters)} m away`
    : `${RATINGS[rating]}, that is the wrong level`;
}

function Summary({
  results,
  loading,
  onAgain,
}: {
  results: Result[];
  loading: boolean;
  onAgain: () => void;
}) {
  return (
    <div className="flex w-full max-w-lg flex-col gap-6">
      <h2 ref={focusHeading} tabIndex={-1} className="text-center outline-none">
        Round complete
      </h2>
      <dl className="grid grid-cols-3 gap-2 text-center">
        {valuesOf(RATINGS).map((rating) => (
          <div key={rating} className="flex flex-col-reverse">
            <dt className="text-sm text-muted-foreground">{RATINGS[rating]}</dt>
            <dd className="text-2xl font-semibold">
              {results.filter(({ score }) => score.rating === rating).length}
            </dd>
          </div>
        ))}
      </dl>
      <ul aria-label="Answers" className="divide-y border-y">
        {results.map(({ lineup, score }) => (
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
            <span className="text-right text-sm text-muted-foreground">
              {describe(score)}
            </span>
          </li>
        ))}
      </ul>
      <SaveAsReviews results={results} />
      <Button className="h-11" disabled={loading} onClick={onAgain}>
        New round
      </Button>
      <Link href="/" className="text-center text-sm underline">
        Back to the start page
      </Link>
    </div>
  );
}

/** Lets the round count for the learning status, if the visitor wants it to. */
function SaveAsReviews({ results }: { results: Result[] }) {
  const [unsaved, setUnsaved] = useState(results);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function save() {
    setSaving(true);
    setError(null);
    const failed: Result[] = [];
    for (const result of unsaved) {
      const outcome = await callApi(() =>
        createApiClient().POST("/lineups/{id}/reviews", {
          params: { path: { id: result.lineup.id } },
          body: { grade: GRADES[result.score.rating] },
        }),
      );
      if (!outcome.ok) {
        failed.push(result);
        setError(`${result.lineup.title}: ${outcome.message}`);
      }
    }
    // Trying again sends only what is missing.
    setUnsaved(failed);
    setSaving(false);
  }

  if (unsaved.length === 0) {
    return (
      <p role="status" className="text-center text-sm">
        The round counts for your learning status.
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-2">
      <Button
        variant="outline"
        className="h-11"
        disabled={saving}
        onClick={save}
      >
        Count as reviews
      </Button>
      <p className="text-sm text-muted-foreground">
        Plans the next reviews like the grades in practice: spot on is Good,
        close is Hard, and what you missed comes back tomorrow.
      </p>
      <FormError message={error} />
    </div>
  );
}
