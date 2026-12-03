import { useId, type ReactNode, type Ref } from "react";
import { cn } from "~/lib/cn";

type PanelProps = {
  /** Panel title. A panel with a title is a named section landmark. */
  title?: string;
  /** Optional badge or action shown beside the title. */
  trailing?: ReactNode;
  /** No inner padding. Used for tables. */
  flush?: boolean;
  /** Keep the panel at the 560px form measure. */
  form?: boolean;
  className?: string;
  /** Lets a screen move focus to the title when its content changes (steps). */
  titleRef?: Ref<HTMLHeadingElement>;
  children: ReactNode;
};

export function Panel({ title, trailing, flush, form, className, titleRef, children }: PanelProps) {
  const titleId = useId();
  return (
    <section
      aria-labelledby={title ? titleId : undefined}
      className={cn(
        "rounded-lg border border-border bg-surface",
        form && "w-full max-w-form",
        !flush && "p-4 sm:p-6",
        className,
      )}
    >
      {title || trailing ? (
        <div className={cn("flex flex-wrap items-center justify-between gap-x-4 gap-y-2", flush ? "px-4 py-3 sm:px-6" : "mb-4")}>
          {title ? (
            <h2 id={titleId} ref={titleRef} tabIndex={titleRef ? -1 : undefined} className="text-heading-2 text-ink outline-none">
              {title}
            </h2>
          ) : null}
          {trailing}
        </div>
      ) : null}
      {children}
    </section>
  );
}
