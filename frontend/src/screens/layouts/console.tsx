import { Outlet, useLoaderData } from "react-router";
import { ConsoleShell } from "~/components/app-shell";
import { Skeleton, SkeletonRegion } from "~/components/skeleton";
import type { Profile } from "~/lib/api";
import { isAdmin } from "~/lib/roles";
import { requireProfile } from "~/lib/session";
import type { Route } from "./+types/console";

/** Every console route is behind this loader. A 401 sends the visitor to /login. */
export async function clientLoader({ request }: Route.ClientLoaderArgs) {
  return requireProfile(request);
}

// The shell renders immediately on first load. It never waits on page data.
export function HydrateFallback() {
  return (
    <ConsoleShell username="">
      <SkeletonRegion className="flex flex-col gap-4">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-4 w-72" />
        <Skeleton className="mt-4 h-40 w-full" />
      </SkeletonRegion>
    </ConsoleShell>
  );
}

export default function ConsoleLayout() {
  const user = useLoaderData<typeof clientLoader>();
  return (
    <ConsoleShell username={user.username} admin={isAdmin(user)}>
      <Outlet context={user satisfies Profile} />
    </ConsoleShell>
  );
}
