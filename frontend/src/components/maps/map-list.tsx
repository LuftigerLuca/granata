import Link from "next/link";
import { getMaps } from "@/lib/maps";

/** The maps of the pool as links. Reads the session, so it needs a Suspense boundary. */
export async function MapList() {
  const maps = await getMaps();
  return (
    <ul className="grid w-full max-w-sm gap-2">
      {maps.map((map) => (
        <li key={map.slug}>
          <Link
            href={`/maps/${map.slug}`}
            className="block rounded-lg border px-4 py-3 font-medium hover:bg-muted"
          >
            {map.name}
          </Link>
        </li>
      ))}
    </ul>
  );
}
