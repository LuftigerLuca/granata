"use client";

import Image from "next/image";
import Link from "next/link";
import { useState } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { LineupProgress } from "@/components/lineups/lineup-progress";
import { SideName } from "@/components/lineups/side-name";
import {
  RadarMap,
  type MapLayer,
  type MapMarker,
} from "@/components/radar-map/radar-map";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { groupLandings } from "@/lib/lineups/landings";
import { mediaUrl } from "@/lib/lineups/media";
import { GRENADE_TYPES, TECHNIQUES } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";
import { cn } from "@/lib/utils";

interface LineupMapProps {
  map: { slug: string; name: string; layers: MapLayer[] };
  /** The lineups to show on this map. */
  lineups: Lineup[];
  /** Whether there may be more lineups that a filter hides. */
  filtered?: boolean;
}

/**
 * A map with a marker where the grenades land. A click on one shows where its lineups are
 * thrown from, with a preview of each; a click on a throw position picks one of them.
 */
export function LineupMap({ map, lineups, filtered }: LineupMapProps) {
  // Lineups and not markers, because a filter can change which lineups share a marker.
  const [landingOf, setLandingOf] = useState<string>();
  const [thrownId, setThrownId] = useState<string>();
  const landings = groupLandings(lineups);
  const selected = landings.find((landing) =>
    landing.lineups.some((l) => l.id === landingOf),
  );
  const choices = selected?.lineups ?? [];
  const thrown = choices.find((l) => l.id === thrownId);
  const previewed = thrown ? [thrown] : choices;

  /** The name of the level a lineup is thrown from, if it lands on another one. */
  const otherLevel = (lineup: Lineup) =>
    lineup.throwLayer === lineup.targetLayer
      ? undefined
      : map.layers.find((l) => l.slug === lineup.throwLayer)?.name;

  const markers: MapMarker[] = [
    ...landings.map((landing) => ({
      id: `landing ${landing.id}`,
      label: `${landing.lineups.map((l) => l.title).join(", ")} (${GRENADE_TYPES[landing.type]})`,
      grenade: landing.type,
      count: landing.lineups.length,
      position: landing.position,
      layer: landing.layer,
      selected: landing === selected,
      everyLayer: landing === selected,
    })),
    ...choices.map((lineup) => {
      const level = otherLevel(lineup);
      return {
        id: `throw ${lineup.id}`,
        label: `Throw position of ${lineup.title}${level ? ` on ${level}` : ""}`,
        position: lineup.throw,
        layer: lineup.throwLayer,
        selected: lineup === thrown,
        everyLayer: true,
      };
    }),
  ];

  function select({ id }: MapMarker) {
    const lineup = choices.find((l) => id === `throw ${l.id}`);
    setThrownId(lineup?.id);
    if (!lineup) {
      setLandingOf(landings.find((l) => id === `landing ${l.id}`)?.id);
    }
  }

  return (
    <div className="grid w-full max-w-6xl gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
      <RadarMap
        layers={map.layers}
        label={`${map.name} radar`}
        markers={markers}
        lines={previewed.map((l) => ({
          id: l.id,
          from: l.throw,
          to: l.target,
        }))}
        onMapClick={() => {
          setLandingOf(undefined);
          setThrownId(undefined);
        }}
        onMarkerClick={select}
      />
      <div className="flex min-w-0 flex-col gap-6">
        <section
          aria-label="Preview"
          aria-live="polite"
          className="flex flex-col gap-3 empty:hidden"
        >
          {previewed.map((lineup) => (
            <LineupPreview
              key={lineup.id}
              lineup={lineup}
              level={otherLevel(lineup)}
            />
          ))}
          {previewed.length === 0 && lineups.length > 0 && (
            <p className="text-sm text-muted-foreground">
              Select where a grenade lands to see where it is thrown from.
            </p>
          )}
        </section>
        <section aria-label="Lineups" className="flex flex-col gap-3">
          <div className="flex items-center justify-between gap-4">
            <h2>Lineups</h2>
            <Link
              href={`/maps/${map.slug}/lineups/new`}
              className={buttonVariants()}
            >
              New lineup
            </Link>
          </div>
          {lineups.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {filtered
                ? "None of the lineups on this map match the filters."
                : "There are no lineups on this map yet."}
            </p>
          ) : (
            <ul className="grid gap-2">
              {lineups.map((lineup) => (
                <li
                  key={lineup.id}
                  className="flex items-center gap-2 rounded-lg border bg-card pr-2 transition-colors hover:border-primary/60"
                >
                  <Link
                    href={`/lineups/${lineup.id}`}
                    className="flex min-w-0 grow items-center gap-3 rounded-lg px-4 py-3 font-medium hover:bg-muted"
                  >
                    <GrenadeIcon type={lineup.grenadeType} />
                    <span className="min-w-0">
                      <span className="block break-words">{lineup.title}</span>
                      {lineup.owner && (
                        <span className="block text-sm font-normal break-words text-muted-foreground">
                          by {lineup.owner}
                        </span>
                      )}
                    </span>
                  </Link>
                  <LineupProgress lineup={lineup} />
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </div>
  );
}

function LineupPreview({ lineup, level }: { lineup: Lineup; level?: string }) {
  const [screenshot] = lineup.media;
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="break-words">{lineup.title}</CardTitle>
        <CardDescription>
          {GRENADE_TYPES[lineup.grenadeType]} · <SideName side={lineup.side} />{" "}
          · {TECHNIQUES[lineup.technique]}
          {level && ` · thrown from ${level}`}
          {lineup.owner && ` · by ${lineup.owner}`}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col items-start gap-3">
        {screenshot && (
          // Not optimized: the image server of Next.js has no session to read it with.
          <Image
            unoptimized
            src={mediaUrl(lineup.id, screenshot.id)}
            alt={`Screenshot of ${lineup.title}`}
            width={1920}
            height={1080}
            className="aspect-video w-full rounded-lg border bg-black"
          />
        )}
        {lineup.tags.length > 0 && (
          <ul aria-label="Tags" className="flex flex-wrap gap-2">
            {lineup.tags.map((tag) => (
              <li key={tag}>
                <Badge variant="secondary">{tag}</Badge>
              </li>
            ))}
          </ul>
        )}
        <Link
          href={`/lineups/${lineup.id}`}
          aria-label={`Open ${lineup.title}`}
          className={cn(buttonVariants({ variant: "outline" }))}
        >
          Open lineup
        </Link>
      </CardContent>
    </Card>
  );
}
