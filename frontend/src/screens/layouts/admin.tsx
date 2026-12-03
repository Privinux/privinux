import { Outlet } from "react-router";
import { AccessDenied } from "~/components/access-denied";
import { PageHeader } from "~/components/page-header";
import { isAdmin } from "~/lib/roles";
import { useUser } from "~/hooks/use-user";

/**
 * Every Administration route is behind this layout. Someone without the admin role who opens
 * an /admin URL directly sees an explanation instead of a screen whose requests would fail.
 * This is a courtesy: the API refuses the same requests with 403 regardless.
 */
export default function AdminLayout() {
  const user = useUser();
  if (!isAdmin(user)) {
    return (
      <>
        <PageHeader title="Administration" />
        <AccessDenied />
      </>
    );
  }
  return <Outlet context={user} />;
}
