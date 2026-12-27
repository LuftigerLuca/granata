"use client";

import { useState } from "react";
import { ThrowReview } from "@/components/demos/throw-review";
import { StatusIcon, StatusOfThrow } from "@/components/demos/throw-status";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { SideName } from "@/components/lineups/side-name";
import { FilterButton, toggle } from "@/components/lineups/lineup-filters";
import {
  RadarMap,
  ThrowPositionIcon,
  type MapLayer,
  type MapMarker,
} from "@/components/radar-map/radar-map";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import {
  filterThrows,
  isMoving,
  MAX_BATCH,
  NO_THROW_FILTERS,
  summarize,
  THROW_STATUSES,
  throwLabel,
  type DemoThrow,
} from "@/lib/demos/throws";
import { GRENADE_TYPES, TECHNIQUES, valuesOf } from "@/lib/lineups/options";
import type { LineupFormValues } from "@/lib/lineups/schema";

interface DemoThrowsProps {
  map: { slug: string; name: string; layers: MapLayer[] };
  throws: DemoThrow[];
}

/** The throws of a demo on the map and in a list, to pick those that become lineups. */
export function DemoThrows({ map, throws }: DemoThrowsProps) {
  const [filters, setFilters] = useState(NO_THROW_FILTERS);
  const [picked, setPicked] = useState<string[]>([]);
  const [reviewing, setReviewing] = useState(false);
  /** What was already typed for a throw, kept when the visitor goes back to pick more. */
  const [drafts, setDrafts] = useState<Record<string, LineupFormValues>>({});

  if (reviewing) {
    return (
      <ThrowReview
        mapSlug={map.slug}
        throws={throws.filter((t) => picked.includes(t.id))}
        drafts={drafts}
        onBack={(changed) => {
          setDrafts({ ...drafts, ...changed });
          setReviewing(false);
        }}
        onCreated={() => {
          // Next.js keeps the page alive when it is left; it starts empty the next time.
          setDrafts({});
          setPicked([]);
          setReviewing(false);
        }}
      />
    );
  }

  const players = [...new Set(throws.map((t) => t.player))].sort((a, b) =>
    a.localeCompare(b),
  );
  const rounds = [...new Set(throws.map((t) => t.round))];
  const shown = filterThrows(throws, filters);
  const highlighted = shown.filter((t) => picked.includes(t.id));
  const pick = (id: string) => setPicked((current) => toggle(current, id));

  /** The name of a level, for throws that land on another one than they are thrown from. */
  const levelName = (t: DemoThrow, slug: string) =>
    t.throwLayer === t.targetLayer
      ? undefined
      : map.layers.find((l) => l.slug === slug)?.name;
  const marker = (t: DemoThrow, end: "throw" | "landing") => {
    const layer = end === "throw" ? t.throwLayer : t.targetLayer;
    const level = levelName(t, layer);
    const selected = picked.includes(t.id);
    return {
      id: `${end} ${t.id}`,
      label: `${end === "throw" ? "Throw" : "Landing"} position of ${throwLabel(t)}${level ? ` on ${level}` : ""}`,
      position: end === "throw" ? t.throw : t.target,
      layer,
      selected,
      muted: !selected,
      everyLayer: selected,
    };
  };

  // The dots come last: they are smaller and would disappear under the pictures.
  const markers: MapMarker[] = [
    ...shown.map((t) => ({ ...marker(t, "landing"), grenade: t.grenadeType })),
    ...shown.map((t) => marker(t, "throw")),
  ];

  return (
    <>
      {throws.length > 0 && (
        <div className="flex w-full max-w-6xl flex-col gap-1">
          <p className="font-medium">{summarize(throws)}</p>
          {throws.some(isMoving) && (
            <p className="text-sm text-muted-foreground">
              When a player moves, the demo only tells where the grenade left
              the hand, not where the lineup starts. Such throws are recognized
              less reliably.
            </p>
          )}
        </div>
      )}
      <section
        aria-label="Filters"
        className="flex w-full max-w-6xl flex-wrap items-center gap-2"
      >
        <div
          role="group"
          aria-label="Grenade types"
          className="flex flex-wrap gap-2"
        >
          {valuesOf(GRENADE_TYPES).map((type) => (
            <FilterButton
              key={type}
              pressed={filters.types.includes(type)}
              onClick={() =>
                setFilters({ ...filters, types: toggle(filters.types, type) })
              }
            >
              <GrenadeIcon type={type} />
              {GRENADE_TYPES[type]}
            </FilterButton>
          ))}
        </div>
        <div role="group" aria-label="Library" className="flex flex-wrap gap-2">
          {valuesOf(THROW_STATUSES).map((status) => (
            <FilterButton
              key={status}
              pressed={filters.statuses.includes(status)}
              onClick={() =>
                setFilters({
                  ...filters,
                  statuses: toggle(filters.statuses, status),
                })
              }
            >
              <StatusIcon status={status} />
              {THROW_STATUSES[status]}
            </FilterButton>
          ))}
        </div>
        <NativeSelect
          aria-label="Player"
          value={filters.player}
          onChange={(event) =>
            setFilters({ ...filters, player: event.target.value })
          }
        >
          <NativeSelectOption value="">All players</NativeSelectOption>
          {players.map((player) => (
            <NativeSelectOption key={player} value={player}>
              {player}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <NativeSelect
          aria-label="Round"
          value={filters.round ?? ""}
          onChange={(event) =>
            setFilters({
              ...filters,
              round: rounds.find((r) => String(r) === event.target.value),
            })
          }
        >
          <NativeSelectOption value="">All rounds</NativeSelectOption>
          {rounds.map((round) => (
            <NativeSelectOption key={round} value={round}>
              Round {round}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <p role="status" className="text-sm text-muted-foreground">
          {shown.length} of {throws.length} throws
        </p>
      </section>
      <div className="grid w-full max-w-6xl gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="flex min-w-0 flex-col gap-3">
          <RadarMap
            layers={map.layers}
            label={`${map.name} radar`}
            markers={markers}
            lines={highlighted.map((t) => ({
              id: t.id,
              from: t.throw,
              to: t.target,
            }))}
            onMarkerClick={({ id }) => pick(id.slice(id.indexOf(" ") + 1))}
          />
          <ul
            aria-label="Legend"
            className="flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted-foreground"
          >
            <li className="flex items-center gap-2">
              <ThrowPositionIcon />
              Thrown from here
            </li>
            <li className="flex items-center gap-2">
              <span className="flex gap-1">
                {valuesOf(GRENADE_TYPES).map((type) => (
                  <GrenadeIcon key={type} type={type} />
                ))}
              </span>
              Lands here
            </li>
          </ul>
        </div>
        <section aria-label="Throws" className="flex min-w-0 flex-col gap-3">
          <p className="text-sm text-muted-foreground">
            Pick throws in the list or on the map. You can change them before
            they are saved.
          </p>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              disabled={picked.length === 0 || picked.length > MAX_BATCH}
              onClick={() => setReviewing(true)}
            >
              Continue with {picked.length} picked
            </Button>
            {picked.length > 0 && (
              <Button variant="ghost" onClick={() => setPicked([])}>
                Clear
              </Button>
            )}
          </div>
          {picked.length > MAX_BATCH && (
            <p role="alert" className="text-sm text-destructive">
              Pick at most {MAX_BATCH} throws at a time.
            </p>
          )}
          {shown.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {throws.length === 0
                ? "No grenade throws were found in this demo."
                : "No throws match the filters."}
            </p>
          ) : (
            <ul className="flex max-h-[36rem] flex-col gap-2 overflow-y-auto">
              {shown.map((t) => {
                const landsOn = levelName(t, t.targetLayer);
                return (
                  <li
                    key={t.id}
                    className="rounded-lg border bg-card transition-colors hover:border-primary/60 hover:bg-muted"
                  >
                    <label className="flex cursor-pointer items-center gap-3 px-3 pt-2 pb-1">
                      <Checkbox
                        aria-label={throwLabel(t)}
                        checked={picked.includes(t.id)}
                        onCheckedChange={() => pick(t.id)}
                      />
                      <GrenadeIcon type={t.grenadeType} />
                      <span className="min-w-0">
                        <span className="block font-medium break-words">
                          {t.player}
                        </span>
                        <span className="block text-sm text-muted-foreground">
                          Round {t.round} · <SideName side={t.side} /> ·{" "}
                          {TECHNIQUES[t.technique]}
                          {landsOn && ` · lands on ${landsOn}`}
                        </span>
                      </span>
                    </label>
                    {/* Outside of the label, so that the link does not pick the throw. */}
                    <div className="px-3 pb-2">
                      <StatusOfThrow demoThrow={t} />
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      </div>
    </>
  );
}
