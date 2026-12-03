import { useLoaderData, useRevalidator } from "react-router";
import { AccessDenied } from "~/components/access-denied";
import { Badge } from "~/components/badge";
import { DataTable, TableError, type Column } from "~/components/data-table";
import { EmptyState } from "~/components/empty-state";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { api, type AdminUser, type Page } from "~/lib/api";
import { loadPage } from "~/lib/load-page";
import { formatLocal } from "~/lib/time";
import { useLoadMore } from "~/hooks/use-load-more";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Users · Privinux" }];

export function clientLoader() {
  return loadPage(() => api.adminUsers({ limit: 20 }));
}

const columns: Column<AdminUser>[] = [
  { key: "username", header: "Username", lead: true, cell: (u) => <span className="font-medium">{u.username}</span> },
  { key: "email", header: "Email", cell: (u) => u.email },
  {
    key: "roles",
    header: "Roles",
    cell: (u) =>
      u.roles.length ? (
        <span className="flex flex-wrap gap-1">
          {u.roles.map((r) => (
            <Badge key={r.id}>{r.name}</Badge>
          ))}
        </span>
      ) : (
        <span className="text-ink-muted">None</span>
      ),
  },
  { key: "created", header: "Created", cell: (u) => formatLocal(u.created_at) },
];

export default function Users() {
  const data = useLoaderData<typeof clientLoader>();

  return (
    <>
      <PageHeader title="Users" description="People with an account in this Privinux." />
      {data.status === "forbidden" ? (
        <AccessDenied what="the user list" />
      ) : data.status === "unavailable" ? (
        <EmptyState notAvailable title="User list">
          The API does not return users yet.
        </EmptyState>
      ) : data.status === "error" ? (
        <Retry message={data.message} />
      ) : (
        <UserTable first={data.page} />
      )}
    </>
  );
}

function Retry({ message }: { message: string }) {
  const { revalidate } = useRevalidator();
  return (
    <Panel flush>
      <TableError title="Could not load users." message={message} onRetry={revalidate} />
    </Panel>
  );
}

function UserTable({ first }: { first: Page<AdminUser> }) {
  const list = useLoadMore(first, (cursor) => api.adminUsers({ cursor, limit: 20 }), "users");
  return (
    <Panel flush>
      <DataTable
        caption="Users"
        columns={columns}
        rows={list.items}
        rowKey={(u) => u.id}
        hasMore={list.hasMore}
        loadingMore={list.loading}
        onLoadMore={list.loadMore}
        empty={<EmptyState bare title="No users yet">Accounts appear here after people register.</EmptyState>}
      />
      <span className="sr-only" role="status">
        {list.announcement}
      </span>
    </Panel>
  );
}
