import Image from "next/image";
import type { ReactNode } from "react";
import {
  RadarMap,
  type MapLayer,
  type MapMarker,
} from "@/components/radar-map/radar-map";
import { SideName } from "@/components/lineups/side-name";
import { Badge } from "@/components/ui/badge";
import { mediaUrl } from "@/lib/lineups/media";
import { GRENADE_TYPES, STRENGTHS, TECHNIQUES } from "@/lib/lineups/options";
import type { Lineup } from "@/lib/lineups/schema";

interface LineupDetailsProps {
  lineup: Lineup;
  map: { name: string; layers: MapLayer[] };
  /** The path of the share for a visitor who got the lineup by link. */
  sharedPath?: string;
}

/** Everything about a lineup: the throw on the map, how to throw it and the screenshots. */
export function LineupDetails({ lineup, map, sharedPath }: LineupDetailsProps) {
  const markers: MapMarker[] = [
    {
      id: "throw",
      label: "Throw position",
      kind: "throw",
      position: lineup.throw,
      layer: lineup.throwLayer,
    },
    {
      id: "target",
      label: "Target",
      kind: "target",
      position: lineup.target,
      layer: lineup.targetLayer,
    },
  ];

  /** The coordinates, and the level on a map that has more than one. */
  function describe({ x, y, z }: Lineup["throw"], layerSlug: string) {
    const coordinates = [x, y, z].filter((v) => v !== undefined).join(", ");
    const layer = map.layers.find((l) => l.slug === layerSlug);
    return map.layers.length > 1 && layer
      ? `${coordinates} (${layer.name})`
      : coordinates;
  }

  return (
    <div className="flex w-full max-w-6xl flex-col gap-8">
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <RadarMap
          layers={map.layers}
          label={`${map.name} radar`}
          initialLayer={lineup.throwLayer}
          markers={markers}
          lines={[{ id: "throw", from: lineup.throw, to: lineup.target }]}
        />
        <div className="flex flex-col gap-6">
          <dl className="grid grid-cols-2 gap-4">
            <Fact term="Grenade">{GRENADE_TYPES[lineup.grenadeType]}</Fact>
            <Fact term="Side">
              <SideName side={lineup.side} />
            </Fact>
            <Fact term="Technique">{TECHNIQUES[lineup.technique]}</Fact>
            <Fact term="Throw strength">{STRENGTHS[lineup.strength]}</Fact>
            <Fact term="Pitch">{lineup.pitch}°</Fact>
            <Fact term="Yaw">{lineup.yaw}°</Fact>
            <Fact term="Throw position">
              {describe(lineup.throw, lineup.throwLayer)}
            </Fact>
            <Fact term="Target">
              {describe(lineup.target, lineup.targetLayer)}
            </Fact>
            {lineup.owner && <Fact term="Owner">{lineup.owner}</Fact>}
            {lineup.copiedFrom && (
              <Fact term="Copied from">{lineup.copiedFrom}</Fact>
            )}
          </dl>
          {lineup.tags.length > 0 && (
            <ul aria-label="Tags" className="flex flex-wrap gap-2">
              {lineup.tags.map((tag) => (
                <li key={tag}>
                  <Badge variant="secondary">{tag}</Badge>
                </li>
              ))}
            </ul>
          )}
          {lineup.description && (
            <p className="whitespace-pre-line break-words">
              {lineup.description}
            </p>
          )}
        </div>
      </div>
      <section aria-label="Screenshots" className="flex flex-col gap-3">
        <h2>Screenshots</h2>
        {lineup.media.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {sharedPath || lineup.owner
              ? "There are no screenshots."
              : "There are no screenshots yet. You can add them when you edit the lineup."}
          </p>
        ) : (
          <ul className="grid gap-4 md:grid-cols-2">
            {lineup.media.map((item, index) => {
              const url = mediaUrl(lineup.id, item.id, sharedPath);
              return (
                <li key={item.id}>
                  <a href={url} target="_blank" rel="noreferrer">
                    {/* Not optimized: the image server of Next.js has no session to read it with. */}
                    <Image
                      unoptimized
                      src={url}
                      alt={`Screenshot ${index + 1}, opens in full size`}
                      width={1920}
                      height={1080}
                      className="aspect-video w-full rounded-lg border bg-black"
                    />
                  </a>
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </div>
  );
}

function Fact({ term, children }: { term: string; children: ReactNode }) {
  return (
    <div>
      <dt className="text-sm text-muted-foreground">{term}</dt>
      <dd className="font-medium">{children}</dd>
    </div>
  );
}
