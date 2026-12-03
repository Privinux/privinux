import { Link } from "react-router";
import { Badge } from "~/components/badge";
import { LinkButton } from "~/components/button";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { useUser } from "~/hooks/use-user";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Overview · Privinux" }];

/**
 * Real state only. The backend does not store the MFA secret on the user and
 * does not persist issued certificates, so those two rows say "Not available
 * yet" and never claim "Not enrolled" or "No certificate". Roles are real.
 */
export default function Overview() {
  const user = useUser();

  return (
    <>
      <PageHeader title="Overview" description="Your access to Linux hosts through Privinux." />

      <div className="flex flex-col gap-6">
        {/* Next step: with MFA and certificate state unknown, the one action is the certificate. */}
        <Panel title="Next step">
          <div className="flex flex-col items-start gap-4">
            <div className="flex flex-col gap-1">
              <h3 className="text-heading-2 text-ink">Request an SSH certificate</h3>
              <p className="max-w-prose text-ink-muted">Paste your public key to get a short-lived certificate for Linux hosts that trust Privinux.</p>
            </div>
            <LinkButton to="/ssh" variant="primary" stackOnMobile>
              Request certificate
            </LinkButton>
          </div>
        </Panel>

        <Panel title="Your access">
          <dl className="m-0 flex flex-col">
            <Row label="Multi-factor authentication" action={<Link to="/mfa">Set up</Link>}>
              <NotAvailable />
            </Row>
            <Row label="SSH certificate" action={<Link to="/ssh">Request certificate</Link>}>
              <NotAvailable />
            </Row>
            <Row label="Roles">
              {user.roles.length ? (
                <span className="flex flex-wrap gap-2">
                  {user.roles.map((r) => (
                    <Badge key={r.id}>{r.name}</Badge>
                  ))}
                </span>
              ) : (
                <span className="text-ink-muted">No roles assigned</span>
              )}
            </Row>
          </dl>
        </Panel>
      </div>
    </>
  );
}

function NotAvailable() {
  return <span className="text-ink-muted">Not available yet</span>;
}

function Row({ label, children, action }: { label: string; children: React.ReactNode; action?: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1 border-t border-border py-3 first:border-t-0 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:gap-4">
      <dt className="text-ink-muted sm:w-64">{label}</dt>
      <dd className="m-0 min-w-0 flex-1 text-ink">{children}</dd>
      {action ? <div className="coarse:flex coarse:min-h-11 coarse:items-center">{action}</div> : null}
    </div>
  );
}
