import { Tooltip } from "@base-ui/react/tooltip";
import { LogOut } from "lucide-react";
import { Form, NavLink } from "react-router";
import { Button } from "~/components/button";
import { cn } from "~/lib/cn";
import { navFor, type NavEntry } from "~/lib/nav";

export type NavVariant = "full" | "rail" | "drawer";

/** One navigation link. The active item uses the accent on accent-subtle. */
export function NavItem({ entry, variant }: { entry: NavEntry; variant: NavVariant }) {
  const Icon = entry.icon;
  const link = (props: React.ComponentPropsWithoutRef<"a"> = {}) => (
    <NavLink
      {...props}
      to={entry.to}
      aria-label={variant === "rail" ? entry.label : undefined}
      className={({ isActive }) =>
        cn(
          "flex items-center gap-2 rounded-md px-3 text-body no-underline hover:no-underline",
          variant === "drawer" ? "h-11" : "h-9 coarse:h-11",
          variant === "rail" && "justify-center px-0",
          isActive ? "bg-accent-subtle font-medium text-accent" : "text-ink-muted hover:bg-surface-subtle hover:text-ink",
        )
      }
    >
      <Icon size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
      {variant === "rail" ? null : <span>{entry.label}</span>}
    </NavLink>
  );

  if (variant !== "rail") return <li>{link()}</li>;

  // Icon-only rail: the label appears as a tooltip on hover and keyboard focus.
  return (
    <li>
      <Tooltip.Root>
        <Tooltip.Trigger render={link()} />
        <Tooltip.Portal>
          <Tooltip.Positioner side="right" sideOffset={8}>
            <Tooltip.Popup className="rounded-md border border-border bg-surface px-2 py-1 text-small text-ink shadow-float">
              {entry.label}
            </Tooltip.Popup>
          </Tooltip.Positioner>
        </Tooltip.Portal>
      </Tooltip.Root>
    </li>
  );
}

/** The sections this user may see (Administration only for admins), plus the signed-in user and Sign out. */
export function SidebarNav({ variant, username, admin }: { variant: NavVariant; username: string; admin: boolean }) {
  const rail = variant === "rail";
  return (
    <nav aria-label="Primary" className="flex h-full min-h-0 flex-col">
      <div className="flex-1 overflow-y-auto">
        {navFor(admin).map((group) => (
          <div key={group.label} className="mb-6 last:mb-0">
            {rail ? (
              <div aria-hidden="true" className="mx-3 mb-2 h-px bg-border" />
            ) : (
              <h2 className="mb-1 px-3 text-small font-medium text-ink-muted">{group.label}</h2>
            )}
            <ul aria-label={rail ? group.label : undefined} className="m-0 flex list-none flex-col gap-0.5 p-0">
              {group.items.map((entry) => (
                <NavItem key={entry.to} entry={entry} variant={variant} />
              ))}
            </ul>
          </div>
        ))}
      </div>

      <div className={cn("border-t border-border pt-3", rail && "flex justify-center")}>
        {rail ? null : <p className="mb-2 truncate px-3 text-small text-ink-muted">{username}</p>}
        <Form method="post" action="/logout">
          <Button
            type="submit"
            variant="ghost"
            className={cn(rail ? "w-10 px-0" : "w-full justify-start", variant === "drawer" && "min-h-11")}
            aria-label={rail ? "Sign out" : undefined}
          >
            <LogOut size={16} strokeWidth={1.5} aria-hidden="true" />
            {rail ? null : "Sign out"}
          </Button>
        </Form>
      </div>
    </nav>
  );
}
