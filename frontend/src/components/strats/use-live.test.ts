import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const api = { PUT: vi.fn(), POST: vi.fn(), DELETE: vi.fn() };
vi.mock("@/lib/api/client", () => ({ createApiClient: () => api }));

import { RETRY_DELAY, useLive } from "./use-live";

/** jsdom has no EventSource. */
class FakeEventSource extends EventTarget {
  static readonly CLOSED = 2;
  static all: FakeEventSource[] = [];
  readyState = 1;
  onmessage?: (event: { data: string }) => void;
  onerror?: () => void;

  constructor(readonly url: string) {
    super();
    FakeEventSource.all.push(this);
  }

  close() {
    this.readyState = FakeEventSource.CLOSED;
  }
}

const session = { version: 1, phase: "p1", sketches: [] };
const ok = { response: { ok: true } };
const params = { path: { id: "7" } };
const latest = () => FakeEventSource.all.at(-1)!;
const receive = (value: object) =>
  act(() => latest().onmessage!({ data: JSON.stringify(value) }));

function setup(live: boolean) {
  return renderHook((props: { live: boolean }) => useLive("7", props.live), {
    initialProps: { live },
  });
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.useFakeTimers();
  FakeEventSource.all = [];
  vi.stubGlobal("EventSource", FakeEventSource);
  api.PUT.mockResolvedValue(ok);
  api.POST.mockResolvedValue(ok);
  api.DELETE.mockResolvedValue(ok);
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("useLive", () => {
  it("follows a session until it ends", () => {
    const { result } = setup(true);
    expect(latest().url).toBe("/api/strats/7/live");
    expect(result.current.session).toBeUndefined();

    receive(session);
    expect(result.current.session).toEqual(session);

    const source = latest();
    act(() => void source.dispatchEvent(new Event("end")));
    expect(result.current.session).toBeUndefined();
    expect(source.readyState).toBe(FakeEventSource.CLOSED);
    expect(FakeEventSource.all).toHaveLength(1);
  });

  it("only connects when there is a session", async () => {
    const { result, rerender, unmount } = setup(false);
    expect(FakeEventSource.all).toHaveLength(0);

    await act(() => result.current.present("p1", true));
    expect(api.PUT).toHaveBeenCalledWith("/strats/{id}/live", {
      params,
      body: { phase: "p1", guestsDraw: true },
    });
    expect(FakeEventSource.all).toHaveLength(1);

    // The page was loaded again and knows about it now.
    rerender({ live: true });
    expect(FakeEventSource.all).toHaveLength(1);
    rerender({ live: false });
    expect(latest().readyState).toBe(FakeEventSource.CLOSED);
    unmount();
  });

  it("leaves the reconnect to the browser, or does it when that gives up", () => {
    const { result, unmount } = setup(true);
    receive(session);
    act(() => latest().onerror!());
    expect(result.current.lost).toBe(true);
    expect(result.current.session).toEqual(session);
    act(() => vi.advanceTimersByTime(RETRY_DELAY));
    expect(FakeEventSource.all).toHaveLength(1);
    receive(session);
    expect(result.current.lost).toBe(false);

    latest().close();
    act(() => latest().onerror!());
    act(() => vi.advanceTimersByTime(RETRY_DELAY));
    expect(FakeEventSource.all).toHaveLength(2);

    latest().close();
    act(() => latest().onerror!());
    unmount();
    vi.advanceTimersByTime(RETRY_DELAY);
    expect(FakeEventSource.all).toHaveLength(2);
  });

  it("sends lines, removes them and ends the session", async () => {
    const { result } = setup(true);
    const points = [
      { x: 1, y: 2, layer: "default" },
      { x: 3, y: 4, layer: "default" },
    ];
    await act(() => result.current.sketch("p1", points));
    expect(api.POST).toHaveBeenCalledWith("/strats/{id}/live/sketches", {
      params,
      body: { phase: "p1", points },
    });
    await act(() => result.current.clear());
    expect(api.DELETE).toHaveBeenLastCalledWith("/strats/{id}/live/sketches", {
      params,
    });
    await act(() => result.current.end());
    expect(api.DELETE).toHaveBeenLastCalledWith("/strats/{id}/live", {
      params,
    });
  });

  it("says why an action failed until the next one", async () => {
    api.PUT.mockResolvedValueOnce({
      error: { message: "no luck" },
      response: { ok: false },
    });
    const { result } = setup(false);
    await act(() => result.current.present("p1", false));
    expect(result.current.error).toBe("no luck");
    expect(FakeEventSource.all).toHaveLength(0);
    await act(() => result.current.present("p1", false));
    expect(result.current.error).toBeNull();
  });
});
