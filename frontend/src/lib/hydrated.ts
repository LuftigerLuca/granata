import { useSyncExternalStore } from "react";

const neverChanges = () => () => {};

/** False in the HTML of the server, true as soon as the page reacts to input. */
export function useHydrated() {
  return useSyncExternalStore(
    neverChanges,
    () => true,
    () => false,
  );
}
