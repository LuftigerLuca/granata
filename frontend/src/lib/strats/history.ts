const MAX_STEPS = 100;

/** A value with the steps that led to it. */
export interface History<T> {
  past: T[];
  present: T;
  future: T[];
  /** Names what the last step changed, while it can still grow. */
  open?: string;
}

export const startHistory = <T>(present: T): History<T> => ({
  past: [],
  present,
  future: [],
});

/**
 * Adds a step. Steps with the same key that directly follow each other are one, e.g. the
 * letters typed into a field or the movements of a dragged marker.
 */
export function addStep<T>(
  { past, present, open }: History<T>,
  next: T,
  key?: string,
): History<T> {
  const grows = key !== undefined && key === open;
  return {
    past: grows ? past : [...past, present].slice(-MAX_STEPS),
    present: next,
    future: [],
    open: key,
  };
}

/** Lets the next step be one of its own, whatever its key is. */
export const closeStep = <T>(history: History<T>): History<T> => ({
  ...history,
  open: undefined,
});

export function undo<T>(history: History<T>): History<T> {
  const { past, present, future } = history;
  if (past.length === 0) {
    return history;
  }
  return {
    past: past.slice(0, -1),
    present: past[past.length - 1],
    future: [present, ...future],
  };
}

export function redo<T>(history: History<T>): History<T> {
  const { past, present, future } = history;
  if (future.length === 0) {
    return history;
  }
  return {
    past: [...past, present],
    present: future[0],
    future: future.slice(1),
  };
}
