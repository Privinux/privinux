import { EmptyState } from "~/components/empty-state";
import { PageHeader } from "~/components/page-header";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Activity · Privinux" }];

/** Not available yet: the API has no per-user event route. */
export default function Activity() {
  return (
    <>
      <PageHeader title="Activity" description="Your recent sign-ins and changes." />
      <EmptyState notAvailable title="Your activity">
        Your own events appear here once the API can return them for a single user.
      </EmptyState>
    </>
  );
}
