"use client";

import { Download, Printer } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";
import { FormError } from "@/components/auth/form-error";
import {
  phasePictures,
  type PhaseChoice,
} from "@/components/strats/phase-pictures";
import { Button, buttonVariants } from "@/components/ui/button";
import { drawPhase, imageFileName } from "@/lib/strats/image";
import type { Strat } from "@/lib/strats/schema";

interface StratExportProps extends PhaseChoice {
  strat: Pick<Strat, "id" | "name" | "side">;
}

/** How long the browser has to start the download. */
const DOWNLOAD_TIME = 60_000;

/** The ways out of the app: all phases on paper, or the shown one as an image. */
export function StratExport({ strat, ...choice }: StratExportProps) {
  const { map, plan, phase, highlighted } = choice;
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const pictures = phasePictures(choice);

  async function download() {
    setError(null);
    setBusy(true);
    // The shapes get their colors from the styles of the page, so they are in it for a moment.
    const host = document.createElement("div");
    host.hidden = true;
    document.body.append(host);
    const root = createRoot(host);
    try {
      const blob = await drawPhase({
        strat,
        mapName: map.name,
        plan,
        phase,
        highlighted,
        pictures: pictures.map(({ layer, level, picture }) => ({
          radar: layer.radar.imagePath,
          level,
          render: (scale) => {
            flushSync(() => root.render(picture(scale)));
            return host.querySelector("svg")!;
          },
        })),
      });
      const link = document.createElement("a");
      link.href = URL.createObjectURL(blob);
      link.download = imageFileName(strat.name, plan, phase);
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), DOWNLOAD_TIME);
    } catch {
      setError("The image could not be created. Please try again.");
    } finally {
      root.unmount();
      host.remove();
      setBusy(false);
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2">
        <Link
          href={`/strats/${strat.id}/print${highlighted === undefined ? "" : `?player=${highlighted}`}`}
          className={buttonVariants({ variant: "outline", size: "sm" })}
        >
          <Printer />
          Print view
        </Link>
        {pictures.length > 0 && (
          <Button
            variant="outline"
            size="sm"
            disabled={busy}
            // Keeps the keyboard focus where it is.
            focusableWhenDisabled
            onClick={download}
          >
            <Download />
            Download phase as image
          </Button>
        )}
      </div>
      <FormError message={error} />
    </div>
  );
}
