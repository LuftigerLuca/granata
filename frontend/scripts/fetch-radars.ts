// Downloads the radar images into public/radar (see docs/radar-data.md).
// The logic lives in src/lib/radar/fetch-radars.ts; this file only wires it to
// the file system and the network. Run with `pnpm fetch:radars`.
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { setTimeout as wait } from "node:timers/promises";
import manifest from "../radars.json" with { type: "json" };
import { fetchRadars } from "../src/lib/radar/fetch-radars.ts";

const outDir = new URL("../public/radar", import.meta.url).pathname;
await mkdir(outDir, { recursive: true });

const { downloaded, unchanged } = await fetchRadars(manifest, outDir, {
  fetch,
  readFile: async (path) => {
    try {
      return await readFile(path);
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === "ENOENT") return undefined;
      throw error;
    }
  },
  writeFile,
  wait,
});

console.log(
  `Radar images: ${downloaded.length} downloaded, ${unchanged.length} already present.`,
);
