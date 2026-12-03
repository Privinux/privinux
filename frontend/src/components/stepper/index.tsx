import { Check } from "lucide-react";
import { cn } from "~/lib/cn";

export type Step = { label: string };

type StepperProps = {
  steps: Step[];
  /** Zero-based index of the current step. Pass steps.length when all are done. */
  current: number;
  className?: string;
};

/**
 * Numbered steps for a short ordered flow. Labeled nodes on tablet and desktop,
 * a "Step n of N" line with a progress rule on mobile. State is always in text.
 */
export function Stepper({ steps, current, className }: StepperProps) {
  const done = current >= steps.length;
  const label = steps[Math.min(current, steps.length - 1)]?.label ?? "";

  return (
    <div className={className}>
      {/* Mobile */}
      <div className="sm:hidden">
        <p className="text-small font-medium text-ink">
          {done ? "All steps done" : `Step ${current + 1} of ${steps.length}: ${label}`}
        </p>
        <div className="mt-2 h-px bg-border" aria-hidden="true">
          <div className="h-px bg-accent" style={{ width: `${(Math.min(current + (done ? 0 : 1), steps.length) / steps.length) * 100}%` }} />
        </div>
      </div>

      {/* Tablet and desktop */}
      <ol className="hidden items-center gap-3 sm:flex">
        {steps.map((step, i) => {
          const state = i < current ? "done" : i === current ? "current" : "upcoming";
          return (
            <li
              key={step.label}
              aria-current={state === "current" ? "step" : undefined}
              className="flex items-center gap-3"
            >
              <span
                aria-hidden="true"
                className={cn(
                  "flex size-6 items-center justify-center rounded-sm border text-small font-medium",
                  state === "done" && "border-success bg-success-subtle text-success",
                  state === "current" && "border-accent bg-accent text-white",
                  state === "upcoming" && "border-border-strong text-ink-muted",
                )}
              >
                {state === "done" ? <Check size={14} strokeWidth={2} /> : i + 1}
              </span>
              <span className={cn("text-body", state === "current" ? "font-medium text-ink" : "text-ink-muted")}>
                {step.label}
                {state === "done" ? <span className="ml-2 text-small font-normal text-success">Done</span> : null}
                {state === "current" ? <span className="sr-only"> (Current step)</span> : null}
              </span>
              {i < steps.length - 1 ? <span aria-hidden="true" className="h-px w-8 bg-border-strong" /> : null}
            </li>
          );
        })}
      </ol>
    </div>
  );
}
