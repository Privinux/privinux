import type { ButtonHTMLAttributes, ReactNode } from "react";
import { Link, type LinkProps } from "react-router";
import { cn } from "~/lib/cn";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";
export type ButtonSize = "sm" | "md";

type StyleOptions = {
  variant?: ButtonVariant;
  size?: ButtonSize;
  /** Full width on mobile, as the templates specify for primary actions. */
  stackOnMobile?: boolean;
  className?: string;
};

const base =
  "inline-flex items-center justify-center gap-2 rounded-md border text-body font-medium " +
  "whitespace-nowrap select-none transition-colors duration-150 no-underline hover:no-underline " +
  "aria-disabled:pointer-events-none aria-disabled:border-border aria-disabled:bg-surface-subtle aria-disabled:text-ink-faint " +
  "disabled:pointer-events-none disabled:border-border disabled:bg-surface-subtle disabled:text-ink-faint";

const variants: Record<ButtonVariant, string> = {
  primary: "border-accent bg-accent text-white hover:bg-accent-hover hover:border-accent-hover hover:text-white",
  secondary: "border-border-strong bg-surface text-ink hover:bg-surface-subtle",
  ghost: "border-transparent bg-transparent text-ink hover:bg-surface-subtle",
  danger: "border-danger bg-danger text-white hover:opacity-90 hover:text-white",
};

const sizes: Record<ButtonSize, string> = {
  md: "h-9 px-4 py-2 coarse:min-h-11",
  sm: "h-8 px-3 py-1 coarse:min-h-11",
};

/** Class names shared by <Button> and <LinkButton> so they always look identical. */
export function buttonClasses({ variant = "secondary", size = "md", stackOnMobile, className }: StyleOptions = {}) {
  return cn(base, variants[variant], sizes[size], stackOnMobile && "max-sm:w-full", className);
}

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> &
  StyleOptions & {
    /**
     * Shown in place of the children while loading ("Requesting…").
     * The button keeps its width so nothing jumps.
     */
    loadingLabel?: string;
    loading?: boolean;
  };

export function Button({
  variant,
  size,
  stackOnMobile,
  className,
  loading,
  loadingLabel,
  children,
  type = "button",
  disabled,
  onClick,
  ...rest
}: ButtonProps) {
  return (
    <button
      {...rest}
      type={type}
      disabled={disabled}
      aria-disabled={loading || undefined}
      aria-busy={loading || undefined}
      // While loading the button stays focusable but does nothing, and a form
      // submit button must not submit twice.
      onClick={loading ? (e) => e.preventDefault() : onClick}
      className={buttonClasses({ variant, size, stackOnMobile, className })}
    >
      {loading && loadingLabel ? (
        <span className="grid">
          <span className="invisible col-start-1 row-start-1">{children}</span>
          <span className="col-start-1 row-start-1">{loadingLabel}</span>
        </span>
      ) : (
        children
      )}
    </button>
  );
}

type LinkButtonProps = LinkProps & StyleOptions & { children: ReactNode };

/** A real link that looks like a button. Use for navigation, never for actions. */
export function LinkButton({ variant, size, stackOnMobile, className, ...rest }: LinkButtonProps) {
  return <Link className={buttonClasses({ variant, size, stackOnMobile, className })} {...rest} />;
}

type ExternalButtonProps = React.AnchorHTMLAttributes<HTMLAnchorElement> & StyleOptions;

export function ExternalLinkButton({ variant, size, stackOnMobile, className, ...rest }: ExternalButtonProps) {
  return <a className={buttonClasses({ variant, size, stackOnMobile, className })} {...rest} />;
}
