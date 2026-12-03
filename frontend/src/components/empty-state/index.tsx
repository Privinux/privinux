import type { ReactNode } from "react";
import { Badge } from "~/components/badge";
import { cn } from "~/lib/cn";

type EmptyStateProps = {
  title: string;
  children?: ReactNode;
  /** The one action that fills this area. */
  action?: ReactNode;
  /** Adds the neutral "Not available yet" badge. */
  notAvailable?: boolean;
  /** Announces the state to screen readers. Use for load errors. */
  error?: boolean;
  /** Drop the outer border when the state sits inside a Panel or table. */
  bare?: boolean;
  className?: string;
};

export function EmptyState({ title, children, action, notAvailable, error, bare, className }: EmptyStateProps) {
  return (
    <div
      role={error ? "alert" : undefined}
      className={cn(
        "flex flex-col items-start gap-3 px-4 py-8 sm:px-6",
        !bare && "rounded-lg border border-border bg-surface",
        className,
      )}
    >
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <h3 className="text-heading-2 text-ink">{title}</h3>
        {notAvailable ? <Badge>Not available yet</Badge> : null}
      </div>
      {children ? <div className="max-w-prose text-ink-muted">{children}</div> : null}
      {action ? <div className="pt-1">{action}</div> : null}
    </div>
  );
}
