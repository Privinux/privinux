import type { ReactNode } from "react";
import { cn } from "~/lib/cn";

/**
 * Neutral label for roles and audit action names. It is never colored by what
 * it says, so "admin" and "guest" look the same.
 */
export function Badge({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-sm bg-surface-subtle px-2 py-0.5 text-small font-medium text-ink-muted",
        className,
      )}
    >
      {children}
    </span>
  );
}
