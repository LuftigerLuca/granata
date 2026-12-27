"use client";

import { ChevronLeftIcon, ChevronRightIcon, XIcon } from "lucide-react";
import Image from "next/image";
import { useState, type KeyboardEvent } from "react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

interface LineupScreenshotsProps {
  /** At least one screenshot, in the order in which they are shown. */
  screenshots: { id: string; url: string }[];
}

/** The screenshots of a lineup. Each one opens in a popup that leads to the others. */
export function LineupScreenshots({ screenshots }: LineupScreenshotsProps) {
  const [index, setIndex] = useState(0);
  const current = screenshots[index];
  const last = screenshots.length - 1;

  /** Stops at both ends. */
  function step(by: number) {
    setIndex((i) => Math.min(Math.max(i + by, 0), last));
  }

  function handleKeyDown(event: KeyboardEvent) {
    // With a modifier, the arrow keys belong to the browser (back and forward).
    if (event.altKey || event.metaKey) return;
    if (event.key === "ArrowLeft") step(-1);
    if (event.key === "ArrowRight") step(1);
  }

  return (
    <Dialog>
      <ul className="grid gap-4 md:grid-cols-2">
        {screenshots.map(({ id, url }, i) => (
          <li key={id}>
            <DialogTrigger
              onClick={() => setIndex(i)}
              className="block w-full cursor-zoom-in rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              {/* Not optimized: the image server of Next.js has no session to read it with. */}
              <Image
                unoptimized
                src={url}
                alt={`Screenshot ${i + 1}, opens in full size`}
                width={1920}
                height={1080}
                className="aspect-video w-full rounded-lg border bg-black"
              />
            </DialogTrigger>
          </li>
        ))}
      </ul>
      {/* As wide as the window allows without the 16:9 picture getting higher than the window. */}
      <DialogContent
        showCloseButton={false}
        onKeyDown={handleKeyDown}
        className="flex w-[min(100vw-1rem,(100dvh-4.75rem)*16/9+1rem)] max-w-none flex-col gap-2 p-2 sm:max-w-none"
      >
        <DialogTitle className="sr-only">Screenshots</DialogTitle>
        <div className="flex h-9 items-center gap-2">
          {last > 0 && (
            <>
              {/* Focusable when disabled: otherwise the focus is lost at both ends. */}
              <Button
                variant="ghost"
                size="icon-lg"
                aria-label="Previous screenshot"
                disabled={index === 0}
                focusableWhenDisabled
                onClick={() => step(-1)}
                className="aria-disabled:opacity-50"
              >
                <ChevronLeftIcon />
              </Button>
              <p role="status" className="tabular-nums">
                <span aria-hidden="true">
                  {index + 1} / {screenshots.length}
                </span>
                <span className="sr-only">
                  Screenshot {index + 1} of {screenshots.length}
                </span>
              </p>
              <Button
                variant="ghost"
                size="icon-lg"
                aria-label="Next screenshot"
                disabled={index === last}
                focusableWhenDisabled
                onClick={() => step(1)}
                className="aria-disabled:opacity-50"
              >
                <ChevronRightIcon />
              </Button>
            </>
          )}
          <DialogClose
            render={
              <Button
                variant="ghost"
                size="icon-lg"
                aria-label="Close"
                className="ml-auto"
              />
            }
          >
            <XIcon />
          </DialogClose>
        </div>
        {/* The key drops the old picture at once, so that it never has the new number. */}
        <Image
          key={current.id}
          unoptimized
          loading="eager"
          src={current.url}
          alt={`Screenshot ${index + 1}`}
          width={1920}
          height={1080}
          className="aspect-video w-full rounded-lg bg-black object-contain"
        />
      </DialogContent>
    </Dialog>
  );
}
