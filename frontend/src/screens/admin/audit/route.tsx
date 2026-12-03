import { useState } from "react";
import { useLoaderData, useRevalidator } from "react-router";
import { AccessDenied } from "~/components/access-denied";
import { Badge } from "~/components/badge";
import { Button } from "~/components/button";
import { DataTable, TableError, type Column } from "~/components/data-table";
import { Dialog } from "~/components/dialog";
import { EmptyState } from "~/components/empty-state";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { api, type AuditEvent, type Page } from "~/lib/api";
import { loadPage } from "~/lib/load-page";
import { formatLocal, formatUtc } from "~/lib/time";
import { useLoadMore } from "~/hooks/use-load-more";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Audit log · Privinux" }];

export function clientLoader() {
  return loadPage(() => api.adminAudit({ limit: 20 }));
}

const columns: Column<AuditEvent>[] = [
  {
    key: "time",
    header: "Time",
    lead: true,
    // Local time, with UTC on hover and keyboard focus.
    cell: (e) => (
      <time dateTime={e.created_at} title={formatUtc(e.created_at)} tabIndex={0} className="rounded-sm font-mono text-mono">
        {formatLocal(e.created_at)}
      </time>
    ),
  },
  { key: "user", header: "User", cell: (e) => e.user ?? <span className="text-ink-muted">Unknown</span> },
  {
    key: "action",
    header: "Action",
    lead: true,
    cell: (e) => <Badge>{e.action}</Badge>,
  },
  { key: "resource", header: "Resource", cell: (e) => <span className="block max-w-64 truncate" title={e.resource}>{e.resource}</span> },
  { key: "ip", header: "IP", cell: (e) => <span className="font-mono text-mono text-ink-muted">{e.ip}</span> },
];

export default function Audit() {
  const data = useLoaderData<typeof clientLoader>();

  return (
    <>
      <PageHeader title="Audit log" description="System activity and user actions." />
      {data.status === "forbidden" ? (
        <AccessDenied what="the audit log" />
      ) : data.status === "unavailable" ? (
        <EmptyState notAvailable title="Audit log">
          The API does not return audit events yet.
        </EmptyState>
      ) : data.status === "error" ? (
        <Retry message={data.message} />
      ) : (
        <AuditTable first={data.page} />
      )}
    </>
  );
}

function Retry({ message }: { message: string }) {
  const { revalidate } = useRevalidator();
  return (
    <Panel flush>
      <TableError title="Could not load the audit log." message={message} onRetry={revalidate} />
    </Panel>
  );
}

function AuditTable({ first }: { first: Page<AuditEvent> }) {
  const list = useLoadMore(first, (cursor) => api.adminAudit({ cursor, limit: 20 }), "events");
  const [selected, setSelected] = useState<AuditEvent | null>(null);

  return (
    <Panel flush>
      <DataTable
        caption="Audit log, newest first"
        columns={columns}
        rows={list.items}
        rowKey={(e) => e.id}
        hasMore={list.hasMore}
        loadingMore={list.loading}
        onLoadMore={list.loadMore}
        rowAction={(e) =>
          e.details ? (
            <Button size="sm" variant="ghost" onClick={() => setSelected(e)}>
              Details
              <span className="sr-only"> for {e.action} at {formatLocal(e.created_at)}</span>
            </Button>
          ) : null
        }
        empty={
          <EmptyState bare title="No events yet.">
            Events appear here after people sign in or change access.
          </EmptyState>
        }
      />
      <span className="sr-only" role="status">
        {list.announcement}
      </span>

      <Dialog open={selected !== null} onOpenChange={(open) => !open && setSelected(null)} title="Event details">
        {selected ? (
          <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-2">
            <Pair label="Action" value={selected.action} />
            <Pair label="User" value={selected.user ?? "Unknown"} />
            <Pair label="Resource" value={selected.resource} />
            <Pair label="IP" value={<span className="font-mono text-mono">{selected.ip}</span>} />
            <Pair label="Time" value={formatLocal(selected.created_at)} />
            <Pair label="Time (UTC)" value={<span className="font-mono text-mono">{formatUtc(selected.created_at)}</span>} />
            <Pair label="Details" value={selected.details} />
          </dl>
        ) : null}
      </Dialog>
    </Panel>
  );
}

function Pair({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="contents">
      <dt className="text-ink-muted">{label}</dt>
      <dd className="m-0 min-w-0 break-words text-ink">{value}</dd>
    </div>
  );
}
