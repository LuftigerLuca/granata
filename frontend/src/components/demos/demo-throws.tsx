"use client";

import { useState } from "react";
import { ThrowReview } from "@/components/demos/throw-review";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { SideName } from "@/components/lineups/side-name";
import { FilterButton, toggle } from "@/components/lineups/lineup-filters";
import {
  RadarMap,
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
  MAX_BATCH,
  NO_THROW_FILTERS,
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

  const markers: MapMarker[] = [
    ...shown.map((t) => ({
      id: t.id,
      label: throwLabel(t),
      grenade: t.grenadeType,
      position: t.throw,
      layer: t.throwLayer,
      selected: picked.includes(t.id),
    })),
    ...highlighted.map((t) => ({
      id: `target ${t.id}`,
      label: `Target of ${throwLabel(t)}`,
      kind: "target" as const,
      position: t.target,
      layer: t.targetLayer,
    })),
  ];

  return (
    <>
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
        <RadarMap
          layers={map.layers}
          label={`${map.name} radar`}
          markers={markers}
          lines={highlighted.map((t) => ({
            id: t.id,
            from: t.throw,
            to: t.target,
          }))}
          onMarkerClick={({ id }) => {
            if (shown.some((t) => t.id === id)) {
              pick(id);
            }
          }}
        />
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
              {shown.map((t) => (
                <li key={t.id}>
                  <label className="flex cursor-pointer items-center gap-3 rounded-lg border bg-card px-3 py-2 transition-colors hover:border-primary/60 hover:bg-muted">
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
                      </span>
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </>
  );
}
