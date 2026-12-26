import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { SaveOutcome } from "./autosave";
import type { StratDraft } from "./schema";

/** A function that saves one draft after the other, each based on the version before. */
export function createStratSaver(id: string, version: number) {
  let current = version;
  return async (draft: StratDraft): Promise<SaveOutcome> => {
    if (draft.name.trim() === "") {
      return { ok: false, message: "Enter a name for the strat." };
    }
    let status: number | undefined;
    const outcome = await callApi(async () => {
      const result = await createApiClient().PUT("/strats/{id}", {
        params: { path: { id } },
        body: { ...draft, version: current },
      });
      status = result.response.status;
      current = result.data?.strat.version ?? current;
      return result;
    });
    return outcome.ok
      ? { ok: true }
      : { ok: false, message: outcome.message, outdated: status === 409 };
  };
}
