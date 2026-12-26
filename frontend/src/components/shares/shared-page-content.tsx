import Link from "next/link";
import { notFound } from "next/navigation";
import type { ReactNode } from "react";
import { CopiedFrom } from "@/components/shares/copied-from";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import { LineupDetails } from "@/components/lineups/lineup-details";
import { CopyToLibrary } from "@/components/shares/copy-to-library";
import { getMap, getMaps } from "@/lib/maps";
import type { Lineup } from "@/lib/lineups/schema";
import {
  getSharedLineup,
  getSharedSet,
  sharedPath,
} from "@/lib/shares/queries";

function SharedHeading({
  title,
  children,
  action,
}: {
  title: string;
  children: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="flex w-full max-w-6xl flex-wrap items-center justify-between gap-4">
      <div className="min-w-0">
        <p className="text-sm text-muted-foreground">{children}</p>
        <h1 className="normal-case break-words">{title}</h1>
      </div>
      {action}
    </div>
  );
}

/** A lineup of somebody else, without the ways to change it. */
async function SharedLineupView({
  lineup,
  path,
  children,
  action,
}: {
  lineup: Lineup;
  /** The path of the share that the lineup belongs to. */
  path: string;
  children: ReactNode;
  action?: ReactNode;
}) {
  const map = await getMap(lineup.map);
  return (
    <>
      <SharedHeading title={lineup.title} action={action}>
        {map.name} · {children}
      </SharedHeading>
      <LineupDetails lineup={lineup} map={map} sharedPath={path} />
    </>
  );
}

/** A lineup shared by link. Reads the session, so it needs a Suspense boundary. */
export async function SharedLineupContent({
  params,
}: {
  params: Promise<{ token: string }>;
}) {
  const { token } = await params;
  const { owner, lineup, libraryId } = await getSharedLineup(token);
  return (
    <SharedLineupView
      lineup={lineup}
      path={sharedPath("lineups", token)}
      action={
        <CopyToLibrary kind="lineups" token={token} libraryId={libraryId} />
      }
    >
      Shared by {owner}
    </SharedLineupView>
  );
}

/** A set shared by link. Reads the session, so it needs a Suspense boundary. */
export async function SharedSetContent({
  params,
}: {
  params: Promise<{ token: string }>;
}) {
  const { token } = await params;
  const [{ owner, set, lineups, libraryId }, maps] = await Promise.all([
    getSharedSet(token),
    getMaps(),
  ]);
  return (
    <>
      <SharedHeading
        title={set.name}
        action={
          <CopyToLibrary kind="sets" token={token} libraryId={libraryId} />
        }
      >
        Shared by {owner}
      </SharedHeading>
      <CopiedFrom owner={set.copiedFrom} />
      {set.description && (
        <p className="whitespace-pre-line break-words">{set.description}</p>
      )}
      {lineups.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          There are no lineups in this set yet.
        </p>
      ) : (
        <ol className="grid gap-2">
          {lineups.map((lineup) => (
            <li key={lineup.id}>
              <Link
                href={`${sharedPath("sets", token)}/lineups/${lineup.id}`}
                className="flex items-center gap-3 rounded-lg border bg-card px-4 py-3 transition-colors hover:border-primary/60 hover:bg-muted"
              >
                <GrenadeIcon type={lineup.grenadeType} />
                <span className="min-w-0">
                  <span className="block font-medium break-words">
                    {lineup.title}
                  </span>
                  <span className="text-sm text-muted-foreground">
                    {maps.find((map) => map.slug === lineup.map)?.name}
                  </span>
                </span>
              </Link>
            </li>
          ))}
        </ol>
      )}
    </>
  );
}

/** One lineup of a shared set. Reads the session, so it needs a Suspense boundary. */
export async function SharedSetLineupContent({
  params,
}: {
  params: Promise<{ token: string; lineupId: string }>;
}) {
  const { token, lineupId } = await params;
  const { owner, set, lineups } = await getSharedSet(token);
  const lineup = lineups.find((l) => l.id === lineupId);
  if (!lineup) {
    notFound();
  }
  const path = sharedPath("sets", token);
  return (
    <SharedLineupView lineup={lineup} path={path}>
      <Link href={path} className="underline">
        {set.name}
      </Link>{" "}
      · Shared by {owner}
    </SharedLineupView>
  );
}
