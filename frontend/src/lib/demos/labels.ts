import type { Demo } from "@/lib/demos/upload";

/** The badge of each status. */
export const DEMO_STATUSES = {
  uploading: { label: "Upload not finished", variant: "outline" },
  waiting: { label: "Waiting", variant: "secondary" },
  running: { label: "Processing…", variant: "secondary" },
  done: { label: "Done", variant: "default" },
  failed: { label: "Failed", variant: "destructive" },
} as const satisfies Record<Demo["status"], object>;

/** What went wrong, and what helps. */
export const DEMO_PROBLEMS: Record<NonNullable<Demo["problem"]>, string> = {
  incomplete: "The file ends too early. Download the demo again.",
  damaged: "The file is damaged. Download the demo again.",
  unknown_map: "Granata does not have the map of this demo.",
  internal: "Something went wrong on the server. Upload the demo once more.",
};

/** A size to read. */
export const megabytes = (bytes: number) =>
  `${Math.ceil(bytes / 1_000_000)} MB`;
