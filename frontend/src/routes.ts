import { index, layout, route, type RouteConfig } from "@react-router/dev/routes";

/**
 * The route table from DESIGN.md. One file per screen, code-split per route.
 * Old template paths redirect to their new homes until phase 6 removes the old UI.
 */
export default [
  // Public
  index("screens/landing/route.tsx"),
  layout("screens/layouts/public.tsx", [
    route("login", "screens/login/route.tsx"),
    route("register", "screens/register/route.tsx"),
  ]),
  route("logout", "screens/logout/route.tsx"),

  // Console: every route below is behind the signed-in check.
  layout("screens/layouts/console.tsx", [
    // My access
    route("overview", "screens/overview/route.tsx"),
    route("ssh", "screens/ssh/route.tsx"),
    route("mfa", "screens/mfa/route.tsx"),
    route("profile", "screens/profile/route.tsx"),
    route("activity", "screens/activity/route.tsx"),
    // Administration: behind the admin layout, which shows "no access" without the admin role.
    layout("screens/layouts/admin.tsx", [
      route("admin/users", "screens/admin/users/route.tsx"),
      route("admin/roles", "screens/admin/roles/route.tsx"),
      route("admin/audit", "screens/admin/audit/route.tsx"),
    ]),
  ]),

  // Old template paths
  route("dashboard", "screens/redirects/route.tsx", { id: "old-dashboard" }),
  route("ssh-cert", "screens/redirects/route.tsx", { id: "old-ssh-cert" }),
  route("enable-mfa", "screens/redirects/route.tsx", { id: "old-enable-mfa" }),
  route("profile/edit", "screens/redirects/route.tsx", { id: "old-profile-edit" }),
  route("audit", "screens/redirects/route.tsx", { id: "old-audit" }),
  route("roles", "screens/redirects/route.tsx", { id: "old-roles" }),

  route("*", "screens/not-found/route.tsx"),
] satisfies RouteConfig;
