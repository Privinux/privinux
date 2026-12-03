import { redirect } from "react-router";
import { toast } from "~/components/toast";
import { api, ApiError, type Profile } from "~/lib/api";

// True once this tab has seen a signed-in user. It lets us say "Your session
// expired" only to someone who was signed in, not to a first-time visitor.
let hadSession = false;

/**
 * Loads the signed-in user, or sends the visitor to /login.
 * Used by the console layout: every console route is behind it.
 */
export async function requireProfile(request: Request): Promise<Profile> {
  try {
    const profile = await api.profile(request.signal);
    hadSession = true;
    return profile;
  } catch (e) {
    if (e instanceof ApiError && e.unauthenticated) {
      if (hadSession) {
        toast.error("Your session expired. Sign in again.");
        hadSession = false;
      }
      throw redirect("/login");
    }
    throw e;
  }
}

/** For /login and /register: a signed-in visitor goes straight to the console. */
export async function redirectIfSignedIn(request: Request): Promise<null> {
  try {
    await api.profile(request.signal);
    hadSession = true;
  } catch {
    return null;
  }
  throw redirect("/overview");
}

export function endSession() {
  hadSession = false;
}
