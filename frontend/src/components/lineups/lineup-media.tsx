"use client";

import { Trash2 } from "lucide-react";
import Image from "next/image";
import { useRouter } from "next/navigation";
import { useId, useState, useSyncExternalStore, type ChangeEvent } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import {
  fileProblem,
  IMAGE_TYPES,
  MAX_MEDIA,
  mediaUrl,
} from "@/lib/lineups/media";
import type { Lineup } from "@/lib/lineups/schema";

const neverChanges = () => () => {};

/** False in the HTML of the server, true as soon as the page reacts to input. */
function useHydrated() {
  return useSyncExternalStore(
    neverChanges,
    () => true,
    () => false,
  );
}

interface LineupMediaProps {
  lineupId: string;
  media: Lineup["media"];
}

/** The screenshots of a stored lineup. Uploads and deletions take effect right away. */
export function LineupMedia({ lineupId, media }: LineupMediaProps) {
  const router = useRouter();
  const id = useId();
  const [items, setItems] = useState(media);
  /** A local preview of the file that is being uploaded. */
  const [preview, setPreview] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Before that, a chosen file would be lost without a word.
  const hydrated = useHydrated();
  const full = items.length >= MAX_MEDIA;

  async function upload(file: File) {
    const problem = fileProblem(file);
    if (problem) {
      setError(problem);
      return;
    }
    const url = URL.createObjectURL(file);
    setPreview(url);
    const outcome = await callApi(() =>
      createApiClient().POST("/lineups/{id}/media", {
        params: { path: { id: lineupId } },
        // The body is the file itself; the generated type of a binary body is string.
        body: file as unknown as string,
        bodySerializer: (body) => body,
        headers: { "Content-Type": file.type },
      }),
    );
    setPreview(null);
    URL.revokeObjectURL(url);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    const added = outcome.data!;
    setItems((current) => [...current, added]);
    router.refresh();
  }

  async function remove(mediaId: string) {
    const outcome = await callApi(() =>
      createApiClient().DELETE("/lineups/{id}/media/{mediaId}", {
        params: { path: { id: lineupId, mediaId } },
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setItems((current) => current.filter((item) => item.id !== mediaId));
    router.refresh();
  }

  async function run(action: () => Promise<void>) {
    setError(null);
    setBusy(true);
    await action();
    setBusy(false);
  }

  function onFileChange(event: ChangeEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    // Emptied, so that choosing the same file again is a change as well.
    input.value = "";
    if (file) {
      void run(() => upload(file));
    }
  }

  return (
    <section aria-label="Screenshots" className="flex flex-col gap-3">
      <Field data-disabled={busy || full}>
        <FieldLabel htmlFor={id}>Add a screenshot</FieldLabel>
        <Input
          id={id}
          type="file"
          accept={IMAGE_TYPES.join(",")}
          disabled={!hydrated || busy || full}
          onChange={onFileChange}
        />
        <FieldDescription>
          {full
            ? `A lineup can have ${MAX_MEDIA} screenshots. Delete one to add another.`
            : "PNG, JPEG or WebP, at most 10 MB. Images that are not 16:9 get black bars."}
        </FieldDescription>
      </Field>
      <FormError message={error} />
      <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        {items.map((item, index) => (
          <li key={item.id} className="relative">
            {/* Not optimized: the image server of Next.js has no session to read it with. */}
            <Image
              unoptimized
              src={mediaUrl(lineupId, item.id)}
              alt={`Screenshot ${index + 1}`}
              width={1920}
              height={1080}
              className="aspect-video w-full rounded-lg border bg-black object-contain"
            />
            <Button
              type="button"
              variant="secondary"
              size="icon-sm"
              className="absolute right-1 top-1"
              aria-label={`Delete screenshot ${index + 1}`}
              disabled={busy}
              onClick={() => void run(() => remove(item.id))}
            >
              <Trash2 />
            </Button>
          </li>
        ))}
        {preview && (
          <li className="relative">
            <Image
              unoptimized
              src={preview}
              alt="Preview of the new screenshot"
              width={1920}
              height={1080}
              className="aspect-video w-full rounded-lg border bg-black object-contain opacity-50"
            />
            <p
              role="status"
              className="absolute inset-0 flex items-center justify-center text-sm font-medium text-white"
            >
              Uploading…
            </p>
          </li>
        )}
      </ul>
    </section>
  );
}
