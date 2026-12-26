import { useEffect, useState } from "react";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { LiveSession, StratPoint } from "@/lib/strats/schema";

/** How long to wait before connecting again when the browser has given up, in milliseconds. */
export const RETRY_DELAY = 3000;

export interface Live {
  /** What everybody sees, while the strat is live. */
  session?: LiveSession;
  /** Whether the connection is interrupted. */
  lost: boolean;
  /** Why the last action failed. */
  error: string | null;
  /** Shows a phase to everybody, and starts the session if there is none. */
  present: (phase: string, guestsDraw: boolean) => Promise<void>;
  end: () => Promise<void>;
  sketch: (phase: string, points: StratPoint[]) => Promise<void>;
  /** Removes the own lines, or all of them for the owner. */
  clear: () => Promise<void>;
}

/**
 * Follows the live session of a strat. It only connects while there is one, because a browser
 * keeps few connections to a server open at the same time without HTTP/2.
 */
export function useLive(id: string, live: boolean): Live {
  const [connected, setConnected] = useState(live);
  const [session, setSession] = useState<LiveSession>();
  const [lost, setLost] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // The page can learn about a session when it is loaded again.
  const [known, setKnown] = useState(live);
  if (known !== live) {
    setKnown(live);
    setConnected(live);
  }

  useEffect(() => {
    if (!connected) {
      return;
    }
    let source: EventSource;
    let retry: ReturnType<typeof setTimeout>;

    function connect() {
      source = new EventSource(`/api/strats/${id}/live`);
      source.onmessage = ({ data }: MessageEvent<string>) => {
        setSession(JSON.parse(data));
        setLost(false);
      };
      source.addEventListener("end", () => setConnected(false));
      source.onerror = () => {
        setLost(true);
        // The browser only connects again on its own after an interruption, not after an error.
        if (source.readyState === EventSource.CLOSED) {
          retry = setTimeout(connect, RETRY_DELAY);
        }
      };
    }

    connect();
    return () => {
      clearTimeout(retry);
      source.close();
      setSession(undefined);
      setLost(false);
    };
  }, [id, connected]);

  async function run(...[request]: Parameters<typeof callApi>) {
    setError(null);
    const outcome = await callApi(request);
    if (!outcome.ok) {
      setError(outcome.message);
    }
    return outcome.ok;
  }

  const params = { path: { id } };
  return {
    session,
    lost,
    error,
    async present(phase, guestsDraw) {
      const body = { phase, guestsDraw };
      if (
        await run(() =>
          createApiClient().PUT("/strats/{id}/live", { params, body }),
        )
      ) {
        setConnected(true);
      }
    },
    async end() {
      await run(() =>
        createApiClient().DELETE("/strats/{id}/live", { params }),
      );
    },
    async sketch(phase, points) {
      const body = { phase, points };
      await run(() =>
        createApiClient().POST("/strats/{id}/live/sketches", { params, body }),
      );
    },
    async clear() {
      await run(() =>
        createApiClient().DELETE("/strats/{id}/live/sketches", { params }),
      );
    },
  };
}
