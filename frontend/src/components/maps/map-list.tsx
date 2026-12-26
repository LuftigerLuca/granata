import Image from "next/image";
import Link from "next/link";
import { getMaps } from "@/lib/maps";

/** The maps of the pool as links. Reads the session, so it needs a Suspense boundary. */
export async function MapList() {
  const maps = await getMaps();
  return (
    <ul className="grid w-full max-w-5xl grid-cols-2 gap-3 md:grid-cols-4">
      {maps.map((map) => {
        const radar = map.layers.find((layer) => layer.radar)?.radar;
        return (
          <li key={map.slug}>
            <Link
              href={`/maps/${map.slug}`}
              className="group block overflow-hidden rounded-lg border bg-card transition-colors hover:border-primary"
            >
              <span className="block aspect-square bg-radar">
                {radar && (
                  // Decoration, the name of the map is below. A small file that needs no optimizing.
                  <Image
                    unoptimized
                    src={radar.imagePath}
                    alt=""
                    width={radar.width}
                    height={radar.height}
                    className="size-full opacity-80 transition-opacity group-hover:opacity-100"
                  />
                )}
              </span>
              <span className="block border-t px-3 py-2 font-heading text-lg font-semibold tracking-wide uppercase group-hover:text-primary">
                {map.name}
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
