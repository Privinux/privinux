import type { ReactNode } from "react";
import { Button } from "~/components/button";
import { EmptyState } from "~/components/empty-state";
import { Skeleton, SkeletonRegion } from "~/components/skeleton";
import { cn } from "~/lib/cn";

export type Column<Row> = {
  key: string;
  header: string;
  cell: (row: Row) => ReactNode;
  /** Header and cell alignment on tablet and desktop. */
  className?: string;
  /**
   * On mobile each row becomes a card. "lead" cells share the first line
   * (for example the action badge and the time). The rest become label and
   * value pairs in column order, which is the order of importance.
   */
  lead?: boolean;
};

type DataTableProps<Row> = {
  /** Names the table for assistive technology. */
  caption: string;
  columns: Column<Row>[];
  rows: Row[];
  rowKey: (row: Row) => string;
  /** Final empty state, shown inside the table's panel. */
  empty?: ReactNode;
  /** Optional per-row action, such as a "Details" button. */
  rowAction?: (row: Row) => ReactNode;
  loading?: boolean;
  skeletonRows?: number;
  /** "Load more" pagination. */
  hasMore?: boolean;
  loadingMore?: boolean;
  onLoadMore?: () => void;
  /** Compact rows are 40px on desktop. */
  compact?: boolean;
};

const headCell = "bg-surface-subtle px-3 py-2 text-left text-small font-medium text-ink-muted first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6";

export function DataTable<Row>({
  caption,
  columns,
  rows,
  rowKey,
  empty,
  rowAction,
  loading,
  skeletonRows = 8,
  hasMore,
  loadingMore,
  onLoadMore,
  compact = true,
}: DataTableProps<Row>) {
  const lead = columns.filter((c) => c.lead);
  const rest = columns.filter((c) => !c.lead);
  const rowHeight = compact ? "h-10 coarse:h-11" : "h-12";

  if (!loading && rows.length === 0 && empty) {
    return <>{empty}</>;
  }

  return (
    <div>
      {/* Tablet and desktop */}
      <table className="hidden w-full border-collapse sm:table" aria-busy={loading || undefined}>
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} scope="col" className={cn(headCell, c.className)}>
                {c.header}
              </th>
            ))}
            {rowAction ? (
              <th scope="col" className={cn(headCell, "text-right")}>
                <span className="sr-only">Actions</span>
              </th>
            ) : null}
          </tr>
        </thead>
        <tbody>
          {loading
            ? Array.from({ length: skeletonRows }, (_, i) => (
                <tr key={i} className={cn("border-t border-border", rowHeight)}>
                  {columns.map((c) => (
                    <td key={c.key} className="px-3 py-2 first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6">
                      <Skeleton className="h-4 w-3/4" />
                    </td>
                  ))}
                  {rowAction ? <td /> : null}
                </tr>
              ))
            : rows.map((row) => (
                <tr key={rowKey(row)} className={cn("border-t border-border hover:bg-surface-subtle", rowHeight)}>
                  {columns.map((c) => (
                    <td
                      key={c.key}
                      className={cn("px-3 py-2 align-middle text-ink first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6", c.className)}
                    >
                      {c.cell(row)}
                    </td>
                  ))}
                  {rowAction ? <td className="px-3 py-2 text-right last:pr-4 sm:last:pr-6">{rowAction(row)}</td> : null}
                </tr>
              ))}
        </tbody>
      </table>
      {loading ? <span className="sr-only" role="status">Loading</span> : null}

      {/* Mobile: stacked cards. Labels stay in the text, so nothing is lost. */}
      <div className="sm:hidden" role="list" aria-label={caption}>
        {loading ? (
          <SkeletonRegion>
            {Array.from({ length: Math.min(skeletonRows, 5) }, (_, i) => (
              <div key={i} className="flex flex-col gap-2 border-t border-border p-4 first:border-t-0">
                <Skeleton className="h-4 w-1/2" />
                <Skeleton className="h-4 w-3/4" />
              </div>
            ))}
          </SkeletonRegion>
        ) : (
          rows.map((row) => (
            <div key={rowKey(row)} role="listitem" className="flex flex-col gap-2 border-t border-border p-4 first:border-t-0">
              {lead.length ? (
                <div className="flex flex-wrap items-center justify-between gap-2">
                  {lead.map((c) => (
                    <div key={c.key}>{c.cell(row)}</div>
                  ))}
                </div>
              ) : null}
              <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
                {rest.map((c) => (
                  <div key={c.key} className="contents">
                    <dt className="text-small text-ink-muted">{c.header}</dt>
                    <dd className="m-0 min-w-0 break-words text-ink">{c.cell(row)}</dd>
                  </div>
                ))}
              </dl>
              {rowAction ? <div>{rowAction(row)}</div> : null}
            </div>
          ))
        )}
      </div>

      {hasMore ? (
        <div className="flex justify-center border-t border-border p-4">
          <Button variant="secondary" onClick={onLoadMore} loading={loadingMore} loadingLabel="Loading…">
            Load more
          </Button>
        </div>
      ) : null}
    </div>
  );
}

/** Shown when a table fails to load, with the one retry action. */
export function TableError({ title, onRetry }: { title: string; onRetry: () => void }) {
  return (
    <EmptyState bare error title={title}>
      Check your connection and try again.
      <div className="mt-3">
        <Button variant="secondary" onClick={onRetry}>
          Try again
        </Button>
      </div>
    </EmptyState>
  );
}
