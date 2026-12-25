"use client";

import Image from "next/image";
import Link from "next/link";
import { useState } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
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
import { mediaUrl } from "@/lib/lineups/media";
import {
  GRENADE_TYPES,
  SIDES,
  TECHNIQUES,
  valuesOf,
} from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";
import { cn } from "@/lib/utils";

interface LineupMapProps {
  map: { slug: string; name: string; layers: MapLayer[] };
  /** The lineups on this map. */
  lineups: Lineup[];
}

/** Lineups from exactly the same spot, whose markers cover each other. */
const sameSpot = (a: Lineup, b: Lineup) =>
  a.throwLayer === b.throwLayer &&
  a.throw.x === b.throw.x &&
  a.throw.y === b.throw.y;

/**
 * A map with a marker at the throw position of every lineup. A click on a marker
 * shows where the grenade goes and a preview that leads to the lineup.
 */
export function LineupMap({ map, lineups }: LineupMapProps) {
  const [selectedId, setSelectedId] = useState<string>();
  const selected = lineups.find((l) => l.id === selectedId);
  const previewed = selected
    ? lineups.filter((l) => sameSpot(l, selected))
    : [];

  const markers: MapMarker[] = [
    ...lineups.map((lineup) => ({
      id: lineup.id,
      label: `${lineup.title} (${GRENADE_TYPES[lineup.grenadeType]})`,
      grenade: lineup.grenadeType,
      position: lineup.throw,
      layer: lineup.throwLayer,
    })),
    ...previewed.map((lineup) => ({
      id: `target ${lineup.id}`,
      label: `Target of ${lineup.title}`,
      kind: "target" as const,
      position: lineup.target,
      layer: lineup.targetLayer,
    })),
  ];

  return (
    <div className="grid w-full max-w-6xl gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
      <div className="flex flex-col gap-3">
        <RadarMap
          layers={map.layers}
          label={`${map.name} radar`}
          markers={markers}
          lines={previewed.map((l) => ({
            id: l.id,
            from: l.throw,
            to: l.target,
          }))}
          selectedMarkerId={selected?.id}
          onMapClick={() => setSelectedId(undefined)}
          onMarkerClick={({ id }) => {
            if (lineups.some((l) => l.id === id)) {
              setSelectedId(id);
            }
          }}
        />
        <ul
          aria-label="Grenade types"
          className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground"
        >
          {valuesOf(GRENADE_TYPES).map((type) => (
            <li key={type} className="flex items-center gap-1.5">
              <GrenadeIcon type={type} />
              {GRENADE_TYPES[type]}
            </li>
          ))}
        </ul>
      </div>
      <div className="flex min-w-0 flex-col gap-6">
        <section
          aria-label="Preview"
          aria-live="polite"
          className="flex flex-col gap-3 empty:hidden"
        >
          {previewed.map((lineup) => (
            <LineupPreview key={lineup.id} lineup={lineup} />
          ))}
          {previewed.length === 0 && lineups.length > 0 && (
            <p className="text-sm text-muted-foreground">
              Select a marker to preview the lineup.
            </p>
          )}
        </section>
        <section aria-label="Your lineups" className="flex flex-col gap-3">
          <div className="flex items-center justify-between gap-4">
            <h2 className="text-lg font-semibold">Your lineups</h2>
            <Link
              href={`/maps/${map.slug}/lineups/new`}
              className={buttonVariants()}
            >
              New lineup
            </Link>
          </div>
          {lineups.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              You have no lineups on this map yet.
            </p>
          ) : (
            <ul className="grid gap-2">
              {lineups.map((lineup) => (
                <li key={lineup.id}>
                  <Link
                    href={`/lineups/${lineup.id}`}
                    className="flex items-center gap-3 rounded-lg border px-4 py-3 font-medium hover:bg-muted"
                  >
                    <GrenadeIcon type={lineup.grenadeType} />
                    <span className="min-w-0 break-words">{lineup.title}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </div>
  );
}

function LineupPreview({ lineup }: { lineup: Lineup }) {
  const [screenshot] = lineup.media;
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="break-words">{lineup.title}</CardTitle>
        <CardDescription>
          {GRENADE_TYPES[lineup.grenadeType]} · {SIDES[lineup.side]} ·{" "}
          {TECHNIQUES[lineup.technique]}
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
