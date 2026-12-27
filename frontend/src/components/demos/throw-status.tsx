import { CircleCheck, CircleDashed, CircleX } from "lucide-react";
import Link from "next/link";
import {
  statusOf,
  THROW_STATUSES,
  type DemoThrow,
  type ThrowStatus,
} from "@/lib/demos/throws";

const ICONS = {
  hit: <CircleCheck aria-hidden className="size-4 shrink-0" />,
  missed: <CircleX aria-hidden className="size-4 shrink-0" />,
  unknown: <CircleDashed aria-hidden className="size-4 shrink-0" />,
};

/** The symbol of a status, always next to a text that names it. */
export const StatusIcon = ({ status }: { status: ThrowStatus }) =>
  ICONS[status];

/** Whether a throw is in the library, with the way to its lineup and how far it missed. */
export function StatusOfThrow({
  demoThrow,
  newTab,
}: {
  demoThrow: DemoThrow;
  /** Opens the lineup in a new tab, for places where something could get lost. */
  newTab?: boolean;
}) {
  const { match } = demoThrow;
  const status = statusOf(demoThrow);
  return (
    <p className="flex items-start gap-2 text-sm text-muted-foreground">
      <span className="flex h-5 items-center">
        <StatusIcon status={status} />
      </span>
      <span className="min-w-0 break-words">
        {THROW_STATUSES[status]}
        {match && (
          <>
            {": "}
            <Link
              href={`/lineups/${match.lineupId}`}
              target={newTab ? "_blank" : undefined}
              className="text-foreground underline"
            >
              {match.title}
              {newTab && <span className="sr-only"> (opens in a new tab)</span>}
            </Link>
            {!match.hit &&
              ` · landed ${match.otherLevel ? "on another level, " : ""}${Math.round(match.distance)} units from the target`}
          </>
        )}
      </span>
    </p>
  );
}
