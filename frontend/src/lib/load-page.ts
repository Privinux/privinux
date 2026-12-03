import { ApiError, type Page } from "~/lib/api";

/** What a list screen's loader returns. The screen renders one state per case. */
export type PageResult<T> =
  | { status: "ok"; page: Page<T> }
  /** The API route does not exist yet. The screen says "Not available yet". */
  | { status: "unavailable" }
  | { status: "error"; message: string };

/** Fetch the first page and turn every failure into a screen state. A 401 is rethrown so the console redirects to sign in. */
export async function loadPage<T>(fetchPage: () => Promise<Page<T>>): Promise<PageResult<T>> {
  try {
    return { status: "ok", page: await fetchPage() };
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.unauthenticated) throw e;
      if (e.notAvailable) return { status: "unavailable" };
      return { status: "error", message: e.message };
    }
    return { status: "error", message: "Could not load this list." };
  }
}
