export type SaveOutcome =
  | { ok: true }
  | {
      ok: false;
      message: string;
      /** Somebody else changed it, so saving again cannot help. */
      outdated?: boolean;
    };

export interface SaveState {
  status: "saved" | "waiting" | "saving" | "failed" | "outdated";
  /** Why it is not saved. */
  message?: string;
}

/** How long to wait for further changes, in milliseconds. */
export const SAVE_DELAY = 800;

/**
 * Saves the latest version of something shortly after it changed, one request at a time.
 * A version that could not be saved is kept and sent with the next change or `flush`.
 */
export class Autosave<T> {
  #state: SaveState = { status: "saved" };
  #unsaved?: { value: T };
  #timer?: ReturnType<typeof setTimeout>;
  #running?: Promise<void>;
  readonly #listeners = new Set<() => void>();
  readonly #save: (value: T) => Promise<SaveOutcome>;

  constructor(save: (value: T) => Promise<SaveOutcome>) {
    this.#save = save;
  }

  readonly getState = () => this.#state;

  readonly subscribe = (listener: () => void) => {
    this.#listeners.add(listener);
    return () => {
      this.#listeners.delete(listener);
    };
  };

  change(value: T) {
    this.#unsaved = { value };
    if (this.#running || this.#state.status === "outdated") {
      return;
    }
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => void this.flush(), SAVE_DELAY);
    this.#set({ status: "waiting" });
  }

  /** Saves right away what is not saved yet and says whether everything is saved. */
  async flush(): Promise<boolean> {
    clearTimeout(this.#timer);
    if (this.#state.status !== "outdated") {
      this.#running ??= this.#run().finally(() => {
        this.#running = undefined;
      });
      await this.#running;
    }
    return this.#state.status === "saved";
  }

  async #run() {
    while (this.#unsaved) {
      const { value } = this.#unsaved;
      this.#unsaved = undefined;
      this.#set({ status: "saving" });
      const outcome = await this.#save(value);
      if (!outcome.ok) {
        this.#unsaved ??= { value };
        this.#set({
          status: outcome.outdated ? "outdated" : "failed",
          message: outcome.message,
        });
        return;
      }
    }
    this.#set({ status: "saved" });
  }

  #set(state: SaveState) {
    if (state.status !== this.#state.status || state.message) {
      this.#state = state;
      this.#listeners.forEach((listener) => listener());
    }
  }
}
