import { DemoUploads } from "@/components/demos/demo-uploads";
import { getDemos } from "@/lib/demos/queries";
import { getMaps } from "@/lib/maps";

/** The visitor's demos and the upload. Reads the session, so it needs a Suspense boundary. */
export async function DemosContent() {
  const [demos, maps] = await Promise.all([getDemos(), getMaps()]);
  return <DemoUploads demos={demos} maps={maps} />;
}
