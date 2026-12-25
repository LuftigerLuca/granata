import { DemoUploads } from "@/components/demos/demo-uploads";
import { getDemos } from "@/lib/demos/queries";

/** The visitor's demos and the upload. Reads the session, so it needs a Suspense boundary. */
export async function DemosContent() {
  return <DemoUploads demos={await getDemos()} />;
}
