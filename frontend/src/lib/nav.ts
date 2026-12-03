import { History, KeyRound, LayoutDashboard, ScrollText, Shield, ShieldCheck, UserRound, Users, type LucideIcon } from "lucide-react";

export type NavEntry = { to: string; label: string; icon: LucideIcon };
export type NavGroup = { label: string; items: NavEntry[]; adminOnly?: boolean };

/**
 * The two console sections. Administration is marked adminOnly and is shown only to users
 * with the admin role (see navFor). Any link under /admin must live in an adminOnly group.
 */
export const consoleNav: NavGroup[] = [
  {
    label: "My access",
    items: [
      { to: "/overview", label: "Overview", icon: LayoutDashboard },
      { to: "/ssh", label: "SSH certificates", icon: KeyRound },
      { to: "/mfa", label: "MFA", icon: ShieldCheck },
      { to: "/profile", label: "Profile", icon: UserRound },
      { to: "/activity", label: "Activity", icon: History },
    ],
  },
  {
    label: "Administration",
    adminOnly: true,
    items: [
      { to: "/admin/users", label: "Users", icon: Users },
      { to: "/admin/roles", label: "Roles", icon: Shield },
      { to: "/admin/audit", label: "Audit", icon: ScrollText },
    ],
  },
];

/** The navigation a user may see: everything for an admin, everything except adminOnly groups otherwise. */
export function navFor(admin: boolean): NavGroup[] {
  return consoleNav.filter((group) => admin || !group.adminOnly);
}
