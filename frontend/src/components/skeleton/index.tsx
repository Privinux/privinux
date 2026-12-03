import { cn } from "~/lib/cn";

/**
 * Loading placeholder that matches the final layout. The only motion is a
 * slow fade, and reduced-motion turns it off (see base.css).
 */
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden="true" className={cn("animate-pulse rounded-md bg-surface-subtle", className)} />;
}

/** Wraps skeletons so assistive technology hears one "Loading" instead of blocks. */
export function SkeletonRegion({ label = "Loading", className, children }: { label?: string; className?: string; children: React.ReactNode }) {
  return (
    <div aria-busy="true" className={className}>
      <span className="sr-only" role="status">
        {label}
      </span>
      {children}
    </div>
  );
}
