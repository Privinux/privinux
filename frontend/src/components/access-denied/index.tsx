import { Link } from "react-router";
import { EmptyState } from "~/components/empty-state";

/**
 * Shown where a signed-in user is not allowed to be: Administration for someone without the
 * admin role, or a list the server answered with 403. It says what is wrong and what to do.
 */
export function AccessDenied({ what = "Administration" }: { what?: string }) {
  return (
    <EmptyState
      error
      title={`You do not have access to ${what}`}
      action={
        <Link to="/overview" className="font-medium">
          Back to overview
        </Link>
      }
    >
      Only people with the admin role can use this. Ask an administrator to give you the role.
    </EmptyState>
  );
}
