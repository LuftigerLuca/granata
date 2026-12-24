interface ApiResult<T> {
  data?: T;
  error?: { message?: string };
  response: Response;
}

export type Outcome<T> =
  { ok: true; data: T | undefined } | { ok: false; message: string };

/**
 * Runs an API call and turns the three ways it can end into one value:
 * success, an error answer of the contract, or a network failure.
 */
export async function callApi<T>(
  request: () => Promise<ApiResult<T>>,
): Promise<Outcome<T>> {
  try {
    const { data, error, response } = await request();
    if (response.ok) {
      return { ok: true, data };
    }
    return { ok: false, message: error?.message ?? "Something went wrong." };
  } catch {
    return { ok: false, message: "The server is not reachable." };
  }
}
