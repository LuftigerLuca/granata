import Link from "next/link";
import { notFound } from "next/navigation";
import { DemoThrows } from "@/components/demos/demo-throws";
import { DemoUploads } from "@/components/demos/demo-uploads";
import { RoundPicker } from "@/components/demos/round-picker";
import { RoundStratForm } from "@/components/demos/round-strat-form";
import { buttonVariants } from "@/components/ui/button";
import {
  getDemoRound,
  getDemos,
  getDemoWithRounds,
  getDemoWithThrows,
} from "@/lib/demos/queries";
import { roundPath } from "@/lib/demos/round-strat";
import type { SearchParams } from "@/lib/lineups/filters";
import { SIDES, valuesOf } from "@/lib/lineups/options";
import { getMap, getMaps } from "@/lib/maps";

/** The visitor's demos and the upload. Reads the session, so it needs a Suspense boundary. */
export async function DemosContent() {
  const [demos, maps] = await Promise.all([getDemos(), getMaps()]);
  return <DemoUploads demos={demos} maps={maps} />;
}

/** The throws of one demo. Reads the session, so it needs a Suspense boundary. */
export async function DemoContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const { demo, throws } = await getDemoWithThrows(id);
  if (!demo.map) {
    // Not processed yet, or without a result.
    notFound();
  }
  const map = await getMap(demo.map);
  return (
    <>
      <div className="w-full max-w-6xl">
        <Link href="/demos" className="text-sm text-muted-foreground underline">
          Your demos
        </Link>
        <h1 className="normal-case break-all">{demo.fileName}</h1>
      </div>
      <div className="w-full max-w-6xl">
        {demo.rounds ? (
          <Link
            href={`/demos/${demo.id}/strat`}
            className={buttonVariants({ variant: "outline" })}
          >
            Make a strat from a round
          </Link>
        ) : (
          <NoRounds rounds={demo.rounds} />
        )}
      </div>
      <DemoThrows key={demo.id} map={map} throws={throws} />
    </>
  );
}

/** Says why no strat can be made from a demo. */
function NoRounds({ rounds }: { rounds?: number }) {
  return (
    <p className="text-sm text-muted-foreground">
      {rounds === undefined
        ? "This demo was uploaded before Granata could make strats from rounds. Upload it again to use its rounds."
        : "No round of this demo was read to its end, so there is none to make a strat from."}
    </p>
  );
}

/** Makes a strat from a round of a demo. Reads the session, so it needs a Suspense boundary. */
export async function DemoStratContent({
  params,
  searchParams,
}: {
  params: Promise<{ id: string }>;
  searchParams: Promise<SearchParams>;
}) {
  const { id } = await params;
  const { demo, rounds } = await getDemoWithRounds(id);
  if (!demo.map) {
    notFound();
  }
  // Anybody can edit a URL, so a round or a side that does not exist is ignored.
  const query = await searchParams;
  const round =
    rounds.find(({ number }) => String(number) === query.round) ?? rounds[0];
  const side = valuesOf(SIDES).find((s) => s === query.side) ?? "t";
  const [map, details] = await Promise.all([
    getMap(demo.map),
    round && getDemoRound(id, round.number),
  ]);
  return (
    <>
      <div>
        <Link
          href={`/demos/${id}`}
          className="text-sm break-all text-muted-foreground underline"
        >
          {demo.fileName}
        </Link>
        <h1>Make a strat from a round</h1>
      </div>
      {details ? (
        <>
          <RoundPicker
            demo={id}
            rounds={rounds}
            chosen={{ round: round.number, side }}
          />
          <RoundStratForm
            key={roundPath(id, { round: round.number, side })}
            map={map}
            details={details}
            side={side}
          />
        </>
      ) : (
        <NoRounds rounds={demo.rounds} />
      )}
    </>
  );
}
