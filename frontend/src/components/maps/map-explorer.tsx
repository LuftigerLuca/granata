"use client";

import { useState } from "react";
import {
  RadarMap,
  type MapLayer,
  type MapMarker,
  type MapPosition,
} from "@/components/radar-map/radar-map";

interface MapExplorerProps {
  map: { name: string; layers: MapLayer[] };
}

const format = (value: number) => Math.round(value).toString();

/**
 * Shows a map and lets the visitor mark a position: a click places a marker, a
 * click on the marker selects it. The lineup features build on the same map.
 */
export function MapExplorer({ map }: MapExplorerProps) {
  const [position, setPosition] = useState<MapPosition | null>(null);
  const [selected, setSelected] = useState(false);

  const markers: MapMarker[] = position
    ? [
        {
          id: "position",
          label: `Position ${format(position.x)}, ${format(position.y)}`,
          position,
          layer: position.layer,
        },
      ]
    : [];

  return (
    <div className="flex w-full max-w-3xl flex-col gap-3">
      <RadarMap
        layers={map.layers}
        label={`${map.name} radar`}
        markers={markers}
        selectedMarkerId={selected ? "position" : undefined}
        onMapClick={(clicked) => {
          setPosition(clicked);
          setSelected(false);
        }}
        onMarkerClick={() => setSelected(true)}
      />
      <p role="status" className="text-sm text-muted-foreground">
        {position
          ? `${selected ? "Selected marker" : "Marker"} at ${format(position.x)}, ${format(position.y)} (${position.layer})`
          : "Click the map to place a marker."}
      </p>
    </div>
  );
}
