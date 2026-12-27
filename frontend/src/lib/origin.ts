import { useSyncExternalStore } from "react";

const neverChanges = () => () => {};

/** The address of this site, which only the browser knows. */
export function useOrigin() {
  return useSyncExternalStore(
    neverChanges,
    () => window.location.origin,
    () => "",
  );
}
