import { redirect } from "react-router";
import { api } from "~/lib/api";
import { endSession } from "~/lib/session";

/** Sign out is a POST. A plain visit to /logout just goes to sign in. */
export async function clientLoader() {
  return redirect("/login");
}

export async function clientAction() {
  try {
    await api.logout();
  } catch {
    // The cookie may already be gone. Either way the user ends up signed out.
  }
  endSession();
  return redirect("/login");
}
