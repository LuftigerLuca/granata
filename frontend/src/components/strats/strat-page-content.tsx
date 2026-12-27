import Link from "next/link";
import { notFound } from "next/navigation";
import { ForeignNotice } from "@/components/admin/foreign-notice";
import { SideName } from "@/components/lineups/side-name";
import { CopiedFrom } from "@/components/shares/copied-from";
import { CopyStrat, DeleteStrat } from "@/components/strats/strat-actions";
import { StratEditor } from "@/components/strats/strat-editor";
import { StratFilters } from "@/components/strats/strat-filters";
import { StratForm } from "@/components/strats/strat-form";
import { StratView } from "@/components/strats/strat-view";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { NO_FILTERS, type SearchParams } from "@/lib/lineups/filters";
import { getLineups } from "@/lib/lineups/queries";
import { getMap, getMaps, mapName } from "@/lib/maps";
import { parseStratFilters, stratsPath } from "@/lib/strats/filters";
import { getStrat, getStrats } from "@/lib/strats/queries";

/** The form for a new strat. Reads the session, so it needs a Suspense boundary. */
export async function NewStrat() {
  return <StratForm maps={await getMaps()} />;
}

/** The strats of all users, filtered by the query of the URL. Reads the session, so it needs a Suspense boundary. */
export async function StratList({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  const maps = await getMaps();
  const filters = parseStratFilters(await searchParams, maps);
  const strats = await getStrats(filters);
  return (
    <>
      <StratFilters filters={filters} maps={maps} />
      {strats.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          {stratsPath(filters) === "/strats"
            ? "There are no strats yet."
            : "No strat matches the filters."}
        </p>
      ) : (
        <ul className="grid gap-2">
          {strats.map((strat) => (
            <li key={strat.id}>
              <Link
                href={`/strats/${strat.id}`}
                className="block rounded-lg border bg-card px-4 py-3 transition-colors hover:border-primary/60 hover:bg-muted"
              >
                <span className="flex items-center gap-2 font-medium">
                  <span className="min-w-0 break-words">{strat.name}</span>
                  {strat.live && <Badge>Live</Badge>}
                </span>
                <span className="text-sm break-words text-muted-foreground">
                  {mapName(maps, strat.map)} · <SideName side={strat.side} /> ·{" "}
                  {strat.phaseCount === 1
                    ? "1 phase"
                    : `${strat.phaseCount} phases`}
                  {strat.owner && ` · by ${strat.owner}`}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

/** One strat to read. Reads the session, so it needs a Suspense boundary. */
export async function StratContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { strat, plan } = await getStrat((await params).id);
  const map = await getMap(strat.map);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="min-w-0">
          <Link
            href="/strats"
            className="text-sm text-muted-foreground underline"
          >
            Strats
          </Link>
          <h1 className="normal-case break-words">{strat.name}</h1>
          <p className="text-sm text-muted-foreground">
            <Link href={`/maps/${map.slug}`} className="underline">
              {map.name}
            </Link>{" "}
            · <SideName side={strat.side} />
            {strat.owner && ` · by ${strat.owner}`}
          </p>
          <CopiedFrom owner={strat.copiedFrom} />
        </div>
        <div className="flex flex-wrap items-start gap-3">
          {strat.editable && (
            <Link
              href={`/strats/${strat.id}/edit`}
              className={buttonVariants({ variant: "outline" })}
            >
              Edit
            </Link>
          )}
          {strat.owner && <CopyStrat id={strat.id} />}
        </div>
      </div>
      {strat.editable && <ForeignNotice kind="strat" owner={strat.owner} />}
      {strat.description && (
        <p className="break-words whitespace-pre-line">{strat.description}</p>
      )}
      <StratView key={strat.id} strat={strat} map={map} plan={plan} />
    </>
  );
}

/** The editor of a strat. Reads the session, so it needs a Suspense boundary. */
export async function EditStratContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { strat, plan } = await getStrat((await params).id);
  if (!strat.editable) {
    notFound();
  }
  const [map, library] = await Promise.all([
    getMap(strat.map),
    getLineups(strat.map, NO_FILTERS),
  ]);
  return (
    <>
      <h1>Edit strat</h1>
      <p className="text-sm text-muted-foreground">
        {map.name} · <SideName side={strat.side} />
      </p>
      <ForeignNotice kind="strat" owner={strat.owner} />
      {/* Another version from the server starts a fresh editor instead of showing old data. */}
      <StratEditor
        key={`${strat.id} ${strat.version}`}
        strat={strat}
        plan={plan}
        map={map}
        library={library}
      />
      <div>
        <DeleteStrat id={strat.id} name={strat.name} />
      </div>
    </>
  );
}
