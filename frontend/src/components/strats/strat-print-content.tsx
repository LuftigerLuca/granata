import Link from "next/link";
import { SideName } from "@/components/lineups/side-name";
import { PhaseDetails } from "@/components/strats/phase-details";
import { phasePictures } from "@/components/strats/phase-pictures";
import { PlayerBadge } from "@/components/strats/player-badge";
import { PrintButton } from "@/components/strats/print-button";
import { buttonVariants } from "@/components/ui/button";
import type { SearchParams } from "@/lib/lineups/filters";
import { getMap } from "@/lib/maps";
import { phaseTitle, playerName } from "@/lib/strats/plan";
import { getStrat } from "@/lib/strats/queries";
import { cn } from "@/lib/utils";

/** The maps are small on paper, so their markers are larger. */
const MARKER_SCALE = 1.75;

/** A strat on paper: all phases below each other. Reads the session, so it needs a Suspense boundary. */
export async function StratPrintContent({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: Promise<SearchParams>;
}) {
  const { strat, plan } = await getStrat((await params).id);
  const map = await getMap(strat.map);
  const { player } = await searchParams;
  const highlighted = plan.players.find((p) => String(p.slot) === player)?.slot;
  const players = plan.players.filter(
    (p) => highlighted === undefined || p.slot === highlighted,
  );

  return (
    <>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4 print:hidden">
        <Link
          href={`/strats/${strat.id}`}
          className={buttonVariants({ variant: "outline" })}
        >
          Back to the strat
        </Link>
        <PrintButton />
      </div>
      <header className="flex flex-col gap-2">
        <h1 className="normal-case break-words">{strat.name}</h1>
        <p className="text-sm text-muted-foreground">
          {map.name} · <SideName side={strat.side} />
          {strat.owner && ` · by ${strat.owner}`}
        </p>
        {strat.description && (
          <p className="break-words whitespace-pre-line">{strat.description}</p>
        )}
        <ul aria-label="Players" className="flex flex-wrap gap-x-4 gap-y-1">
          {plan.players.map((p) => (
            <li
              key={p.slot}
              className={cn(
                "flex min-w-0 items-center gap-2",
                p.slot === highlighted && "font-bold",
              )}
            >
              <PlayerBadge slot={p.slot} />
              <span className="min-w-0 break-words">{playerName(p)}</span>
            </li>
          ))}
        </ul>
      </header>
      {plan.phases.map((phase, index) => {
        const pictures = phasePictures({
          map,
          plan,
          phase: index,
          highlighted,
        });
        // Several maps need the whole width, one has the texts next to it.
        const wide = pictures.length > 1;
        return (
          <section
            key={phase.id}
            aria-labelledby={`phase-${index}`}
            className="mt-8 break-inside-avoid"
          >
            <h2 id={`phase-${index}`} className="mb-2 break-words">
              {phaseTitle(plan, index)}
            </h2>
            <div
              className={cn(
                "grid items-start gap-4",
                pictures.length === 1 &&
                  "sm:grid-cols-[3fr_2fr] print:grid-cols-[3fr_2fr]",
              )}
            >
              {pictures.length > 0 && (
                <div
                  className={cn(
                    "grid gap-4",
                    wide && "sm:grid-cols-2 print:grid-cols-2",
                  )}
                >
                  {pictures.map(({ layer, level, picture }) => (
                    <figure key={layer.slug} className="min-w-0">
                      <div className="border">{picture(MARKER_SCALE)}</div>
                      {level && (
                        <figcaption className="text-sm text-muted-foreground">
                          {level}
                        </figcaption>
                      )}
                    </figure>
                  ))}
                </div>
              )}
              <div className="flex min-w-0 flex-col gap-3 text-sm">
                <PhaseDetails
                  phase={phase}
                  players={players}
                  className={
                    wide
                      ? "sm:grid sm:grid-cols-2 print:grid print:grid-cols-2"
                      : undefined
                  }
                />
              </div>
            </div>
          </section>
        );
      })}
    </>
  );
}
