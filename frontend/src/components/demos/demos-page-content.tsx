import Link from "next/link";
import { notFound } from "next/navigation";
import { DemoThrows } from "@/components/demos/demo-throws";
import { DemoUploads } from "@/components/demos/demo-uploads";
import { getDemos, getDemoWithThrows } from "@/lib/demos/queries";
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
        <h1 className="text-2xl font-semibold tracking-tight break-all">
          {demo.fileName}
        </h1>
      </div>
      <DemoThrows key={demo.id} map={map} throws={throws} />
    </>
  );
}
