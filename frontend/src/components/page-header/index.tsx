import type { ReactNode } from "react";

type PageHeaderProps = {
  title: string;
  description?: string;
  /** The page's primary action, if it has one. */
  actions?: ReactNode;
};

/**
 * Title, one-line description and page actions, so every console screen reads
 * the same way. The title is the page's only h1. Route changes move focus here.
 */
export function PageHeader({ title, description, actions }: PageHeaderProps) {
  return (
    <header className="mb-6 flex flex-col gap-4 border-b border-border pb-6 sm:flex-row sm:items-start sm:justify-between">
      <div className="flex min-w-0 flex-col gap-1">
        <h1 id="page-title" tabIndex={-1} className="text-heading-1 text-ink outline-none">
          {title}
        </h1>
        {description ? <p className="text-ink-muted">{description}</p> : null}
      </div>
      {actions ? <div className="flex shrink-0 flex-col gap-2 sm:flex-row">{actions}</div> : null}
    </header>
  );
}
