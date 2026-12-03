import { redirect } from "react-router";
import type { Route } from "./+types/redirects";

// Old Go-template paths. Removed with the old UI in phase 6.
// Note: the old /profile showed the dashboard. In this app /profile is the
// edit-profile screen, so that one path is not redirected.
const moved: Record<string, string> = {
  "/dashboard": "/overview",
  "/ssh-cert": "/ssh",
  "/enable-mfa": "/mfa",
  "/profile/edit": "/profile",
  "/audit": "/activity",
  "/roles": "/admin/roles",
};

export function clientLoader({ request }: Route.ClientLoaderArgs) {
  const target = moved[new URL(request.url).pathname];
  return redirect(target ?? "/");
}

export default function Redirect() {
  return null;
}
