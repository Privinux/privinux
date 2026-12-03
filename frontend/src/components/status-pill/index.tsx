import { cn } from "~/lib/cn";

export type StatusTone = "success" | "warning" | "danger" | "neutral";

const tones: Record<StatusTone, { box: string; dot: string }> = {
  success: { box: "bg-success-subtle text-success", dot: "bg-success" },
  warning: { box: "bg-warning-subtle text-warning", dot: "bg-warning" },
  danger: { box: "bg-danger-subtle text-danger", dot: "bg-danger" },
  neutral: { box: "bg-surface-subtle text-ink-muted", dot: "bg-ink-muted" },
};

/**
 * State with a word ("Valid", "Not enrolled", "Planned"). Color reinforces the
 * word and never carries it alone. The dot is the only round shape in the system.
 */
export function StatusPill({ tone = "neutral", children, className }: { tone?: StatusTone; children: string; className?: string }) {
  const t = tones[tone];
  return (
    <span className={cn("inline-flex items-center gap-2 rounded-sm px-2 py-0.5 text-small font-medium", t.box, className)}>
      <span aria-hidden="true" className={cn("size-1.5 rounded-full", t.dot)} />
      {children}
    </span>
  );
}
