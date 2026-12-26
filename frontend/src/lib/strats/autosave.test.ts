import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Autosave, SAVE_DELAY, type SaveOutcome } from "./autosave";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

const failure = (outdated?: boolean): SaveOutcome => ({
  ok: false,
  message: "no luck",
  outdated,
});

function setup() {
  const save = vi.fn<(value: string) => Promise<SaveOutcome>>(async () => ({
    ok: true,
  }));
  const autosave = new Autosave(save);
  const seen: string[] = [];
  autosave.subscribe(() => seen.push(autosave.getState().status));
  return { save, autosave, seen };
}

describe("Autosave", () => {
  it("saves the latest value once, after a pause", async () => {
    const { save, autosave, seen } = setup();
    autosave.change("a");
    await vi.advanceTimersByTimeAsync(SAVE_DELAY - 1);
    autosave.change("b");
    await vi.advanceTimersByTimeAsync(SAVE_DELAY - 1);
    expect(save).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(1);
    expect(save).toHaveBeenCalledExactlyOnceWith("b");
    expect(seen).toEqual(["waiting", "saving", "saved"]);
  });

  it("sends changes made during a request afterwards", async () => {
    const { save, autosave } = setup();
    let finish: (outcome: SaveOutcome) => void = () => {};
    save.mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    autosave.change("a");
    const done = autosave.flush();
    autosave.change("b");
    autosave.change("c");
    await vi.advanceTimersByTimeAsync(SAVE_DELAY);
    expect(save).toHaveBeenCalledTimes(1);

    finish({ ok: true });
    expect(await done).toBe(true);
    expect(save.mock.calls).toEqual([["a"], ["c"]]);
  });

  it("keeps what could not be saved", async () => {
    const { save, autosave } = setup();
    save.mockResolvedValueOnce(failure());
    autosave.change("a");
    expect(await autosave.flush()).toBe(false);
    expect(autosave.getState()).toEqual({
      status: "failed",
      message: "no luck",
    });

    expect(await autosave.flush()).toBe(true);
    expect(save.mock.calls).toEqual([["a"], ["a"]]);
  });

  it("does not bring back an old value after a failure", async () => {
    const { save, autosave } = setup();
    save.mockImplementationOnce(async () => {
      autosave.change("b");
      return failure();
    });
    autosave.change("a");
    await autosave.flush();
    await autosave.flush();
    expect(save.mock.calls).toEqual([["a"], ["b"]]);
  });

  it("stops when somebody else changed it", async () => {
    const { save, autosave } = setup();
    save.mockResolvedValueOnce(failure(true));
    autosave.change("a");
    await autosave.flush();
    autosave.change("b");
    await vi.advanceTimersByTimeAsync(SAVE_DELAY);

    expect(await autosave.flush()).toBe(false);
    expect(autosave.getState().status).toBe("outdated");
    expect(save).toHaveBeenCalledTimes(1);
  });

  it("has nothing to do without a change", async () => {
    const { save, autosave, seen } = setup();
    expect(await autosave.flush()).toBe(true);
    expect(save).not.toHaveBeenCalled();
    expect(seen).toEqual([]);
  });

  it("does not tell who stopped listening", () => {
    const { autosave } = setup();
    const listener = vi.fn();
    autosave.subscribe(listener)();
    autosave.change("a");
    expect(listener).not.toHaveBeenCalled();
  });
});
