import { useId, type ComponentProps, type ReactNode } from "react";
import { cn } from "~/lib/cn";

/** Accessibility props that Field hands to whatever control it wraps. */
export type ControlProps = {
  id: string;
  "aria-describedby"?: string;
  "aria-invalid"?: true;
};

type FieldProps = {
  label: string;
  hint?: ReactNode;
  /** Inline error. Starts with a word, is linked to the control, and is announced. */
  error?: string | undefined;
  /** Required fields are not starred. Optional ones say so. */
  optional?: boolean;
  className?: string;
  children: (control: ControlProps) => ReactNode;
};

/**
 * Label, control, hint and inline error as one unit.
 *
 *   <Field label="Username">{(c) => <Input {...c} name="username" />}</Field>
 */
export function Field({ label, hint, error, optional, className, children }: FieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint ? hintId : null, error ? errorId : null].filter(Boolean).join(" ") || undefined;

  return (
    <div className={cn("flex flex-col gap-1", className)}>
      <label htmlFor={id} className="text-body font-medium text-ink">
        {label}
        {optional ? <span className="font-normal text-ink-muted"> (optional)</span> : null}
      </label>
      {children({ id, "aria-describedby": describedBy, ...(error ? { "aria-invalid": true as const } : {}) })}
      {hint ? (
        <p id={hintId} className="text-small text-ink-muted">
          {hint}
        </p>
      ) : null}
      {error ? (
        <p id={errorId} role="alert" className="text-small text-danger">
          {error}
        </p>
      ) : null}
    </div>
  );
}

/** Form-level error line, above the submit button. Starts with the word "Error" and is announced. */
export function FormError({ message }: { message: string | undefined }) {
  if (!message) return null;
  return (
    <p role="alert" className="text-body text-danger">
      Error: {message}
    </p>
  );
}

const control =
  "w-full rounded-md border border-border-strong bg-surface px-3 py-2 text-ink " +
  "hover:border-ink-faint read-only:bg-surface-subtle read-only:hover:border-border-strong " +
  "aria-[invalid=true]:border-danger disabled:bg-surface-subtle disabled:text-ink-faint";

export function Input({ className, ...rest }: ComponentProps<"input">) {
  return <input className={cn(control, "h-9 coarse:h-11", className)} {...rest} />;
}

export function Textarea({ className, ...rest }: ComponentProps<"textarea">) {
  return <textarea className={cn(control, "min-h-24 resize-y", className)} {...rest} />;
}

export function Select({ className, children, ...rest }: ComponentProps<"select">) {
  return (
    <select className={cn(control, "h-9 coarse:h-11", className)} {...rest}>
      {children}
    </select>
  );
}
