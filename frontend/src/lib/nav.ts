import { History, KeyRound, LayoutDashboard, ScrollText, Shield, ShieldCheck, UserRound, Users, type LucideIcon } from "lucide-react";

export type NavEntry = { to: string; label: string; icon: LucideIcon };
export type NavGroup = { label: string; items: NavEntry[] };

/**
 * The two console sections. Administration is visible to every signed-in user
 * today, because admin authorization does not exist yet (see PROJECT_STATUS P1).
 * Once the API reports roles, hide it for non-admins here.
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
    items: [
      { to: "/admin/users", label: "Users", icon: Users },
      { to: "/admin/roles", label: "Roles", icon: Shield },
      { to: "/admin/audit", label: "Audit", icon: ScrollText },
    ],
  },
];
