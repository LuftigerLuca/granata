"use client";

import { Trash2 } from "lucide-react";
import {
  useEffect,
  useId,
  useRef,
  useState,
  type ChangeEvent,
  type ComponentProps,
} from "react";
import { FormError } from "@/components/auth/form-error";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import {
  Progress,
  ProgressLabel,
  ProgressValue,
} from "@/components/ui/progress";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { demoProblem, uploadDemo, type Demo } from "@/lib/demos/upload";
import { useHydrated } from "@/lib/hydrated";

/** How often the status is asked for while a demo is processed, in milliseconds. */
const POLL_INTERVAL = 2000;

const STATUSES: Record<
  Demo["status"],
  { label: string; variant: ComponentProps<typeof Badge>["variant"] }
> = {
  uploading: { label: "Upload not finished", variant: "outline" },
  waiting: { label: "Waiting", variant: "secondary" },
  running: { label: "Checking…", variant: "secondary" },
  done: { label: "Checked", variant: "default" },
  failed: { label: "Failed", variant: "destructive" },
};

const PROBLEMS: Record<NonNullable<Demo["problem"]>, string> = {
  incomplete:
    "The file ends too early. Download the demo again and upload it once more.",
  damaged: "The file is damaged. Download the demo again.",
  internal: "Something went wrong on the server. Upload the demo once more.",
};

const megabytes = (bytes: number) => `${Math.ceil(bytes / 1_000_000)} MB`;

/** Uploads demos and shows the state of their processing. */
export function DemoUploads({ demos }: { demos: Demo[] }) {
  const id = useId();
  const [items, setItems] = useState(demos);
  /** The demo that this page is uploading. */
  const [active, setActive] = useState<Demo | null>(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const cancel = useRef<AbortController>(null);
  // Before that, a chosen file would be lost without a word.
  const hydrated = useHydrated();
  const processing = items.some(
    ({ status }) => status === "waiting" || status === "running",
  );

  useEffect(() => {
    if (!processing) {
      return;
    }
    let stopped = false;
    let timer = setTimeout(poll, POLL_INTERVAL);
    async function poll() {
      const outcome = await callApi(() => createApiClient().GET("/demos"));
      if (stopped) {
        return;
      }
      // After a failure the old state stays until the next answer.
      if (outcome.ok) {
        setItems(outcome.data!);
      }
      timer = setTimeout(poll, POLL_INTERVAL);
    }
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [processing]);

  useEffect(() => {
    if (!uploading) {
      return;
    }
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [uploading]);

  async function upload(file: File) {
    const problem = demoProblem(file);
    setError(problem);
    if (problem) {
      return;
    }
    const controller = new AbortController();
    cancel.current = controller;
    setUploading(true);
    const result = await uploadDemo(file, {
      onProgress: setActive,
      signal: controller.signal,
    });
    setUploading(false);
    setActive(null);
    if (result.status === "failed") {
      setError(result.message);
    }
    if (result.status === "uploaded") {
      const { demo } = result;
      setItems((current) => [
        demo,
        ...current.filter((item) => item.id !== demo.id),
      ]);
    }
  }

  async function remove(demoId: string) {
    setError(null);
    const outcome = await callApi(() =>
      createApiClient().DELETE("/demos/{id}", {
        params: { path: { id: demoId } },
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setItems((current) => current.filter((item) => item.id !== demoId));
  }

  function onFileChange(event: ChangeEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    // Emptied, so that choosing the same file again is a change as well.
    input.value = "";
    if (file) {
      void upload(file);
    }
  }

  const listed = items.filter((item) => item.id !== active?.id);
  return (
    <div className="flex w-full max-w-xl flex-col gap-6">
      <Field data-disabled={uploading}>
        <FieldLabel htmlFor={id}>Upload a demo</FieldLabel>
        <Input
          id={id}
          type="file"
          accept=".dem"
          disabled={!hydrated || uploading}
          onChange={onFileChange}
        />
        <FieldDescription>
          A CS2 demo (.dem) of at most 600 MB. For now Granata only checks that
          the file is complete; picking grenade throws from it comes next.
        </FieldDescription>
      </Field>
      <FormError message={error} />
      {active && (
        <div className="flex flex-col gap-2">
          <Progress value={active.received} max={active.size}>
            <ProgressLabel className="min-w-0 break-all">
              Uploading {active.fileName}
            </ProgressLabel>
            <ProgressValue />
          </Progress>
          <div className="flex items-center justify-between gap-2">
            <p className="text-sm text-muted-foreground">
              Keep this page open until the upload has ended.
            </p>
            <Button
              type="button"
              variant="outline"
              onClick={() => cancel.current!.abort()}
            >
              Cancel
            </Button>
          </div>
        </div>
      )}
      {listed.length === 0 ? (
        !active && (
          <p className="text-center text-sm text-muted-foreground">
            You have no demos yet.
          </p>
        )
      ) : (
        <ul aria-label="Demos" className="flex flex-col gap-3">
          {listed.map((demo) => (
            <li
              key={demo.id}
              className="flex items-start gap-3 rounded-lg border p-3"
            >
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <p className="font-medium break-all">{demo.fileName}</p>
                <p className="text-sm text-muted-foreground">
                  {megabytes(demo.size)}
                </p>
                {demo.problem && (
                  <p className="text-sm">{PROBLEMS[demo.problem]}</p>
                )}
              </div>
              <Badge role="status" variant={STATUSES[demo.status].variant}>
                {STATUSES[demo.status].label}
              </Badge>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={`Delete ${demo.fileName}`}
                onClick={() => void remove(demo.id)}
              >
                <Trash2 />
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
