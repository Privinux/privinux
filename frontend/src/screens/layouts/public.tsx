import { Outlet } from "react-router";
import { PublicShell } from "~/components/app-shell";

/** Sign in and register: wordmark-only header on the paper background. */
export default function PublicLayout() {
  return (
    <PublicShell variant="minimal">
      <Outlet />
    </PublicShell>
  );
}
