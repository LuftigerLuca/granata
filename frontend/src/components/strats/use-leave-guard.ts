import { useRouter } from "next/navigation";
import { useEffect } from "react";
import type { Autosave } from "@/lib/strats/autosave";

const QUESTION = "Your latest changes are not saved. Leave anyway?";

/**
 * Keeps unsaved changes from getting lost: closing the page asks first, and a link waits until
 * everything is saved, or asks when that fails. Next.js cannot hold back the back button, so
 * leaving that way only saves. Returns a function that leads to another page like a link.
 */
export function useLeaveGuard<T>(autosave: Autosave<T>) {
  const router = useRouter();

  async function leave(path: string) {
    if ((await autosave.flush()) || window.confirm(QUESTION)) {
      router.push(path);
      // The other pages show the strat as it was before.
      router.refresh();
    }
  }

  useEffect(() => {
    const saved = () => autosave.getState().status === "saved";

    function onBeforeUnload(event: BeforeUnloadEvent) {
      if (!saved()) {
        event.preventDefault();
      }
    }

    function onClick(event: MouseEvent) {
      const link = (event.target as Element).closest("a");
      const newTab =
        event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey;
      if (!link || link.target || newTab || saved()) {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      void autosave.flush().then((done) => {
        if (done || window.confirm(QUESTION)) {
          router.push(link.pathname + link.search);
        }
      });
    }

    window.addEventListener("beforeunload", onBeforeUnload);
    // Before Next.js sees the click.
    document.addEventListener("click", onClick, true);
    return () => {
      window.removeEventListener("beforeunload", onBeforeUnload);
      document.removeEventListener("click", onClick, true);
      void autosave.flush();
    };
  }, [autosave, router]);

  return leave;
}
