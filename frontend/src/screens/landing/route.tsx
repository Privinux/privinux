import { ArrowDown, ArrowRight } from "lucide-react";
import { PublicShell } from "~/components/app-shell";
import { ExternalLinkButton, LinkButton } from "~/components/button";
import { CodeBlock } from "~/components/code-block";
import { DataTable, type Column } from "~/components/data-table";
import { Panel } from "~/components/panel";
import { StatusPill, type StatusTone } from "~/components/status-pill";
import { site } from "~/lib/site";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [
  { title: "Privinux: identity for Linux, without Active Directory" },
  {
    name: "description",
    content: "Privinux is a self-hosted, source-available identity and privileged access platform for Linux. A lower-cost alternative to Active Directory.",
  },
];

type Status = "Available" | "In progress" | "Planned";
const tone: Record<Status, StatusTone> = { Available: "success", "In progress": "warning", Planned: "neutral" };

type Row = { id: string; capability: string; equivalent: string; status: Status };

/**
 * Every row states what the code does today. A row never promises more than
 * its status (DESIGN.md, "Honesty rule for the landing page"). Update this
 * table as capabilities ship.
 */
const rows: Row[] = [
  { id: "accounts", capability: "Central accounts and sign-in", equivalent: "Users, registration, sign-in", status: "Available" },
  { id: "directory", capability: "Directory integration", equivalent: "Works with OpenLDAP and other directories", status: "Planned" },
  { id: "mfa", capability: "Multi-factor authentication", equivalent: "TOTP enrollment. Not yet required at sign-in", status: "In progress" },
  { id: "roles", capability: "Group-based access", equivalent: "Roles. Enforcement in progress", status: "In progress" },
  { id: "policy", capability: "Privileged access policies", equivalent: "Access policies", status: "Planned" },
  { id: "login", capability: "Linux login on managed hosts", equivalent: "PAM and NSS modules (prototype)", status: "In progress" },
  { id: "ssh", capability: "Privileged SSH", equivalent: "SSH certificate authority", status: "In progress" },
  { id: "audit", capability: "Audit trail", equivalent: "Audit log (partial)", status: "In progress" },
];

const columns: Column<Row>[] = [
  { key: "capability", header: "Active Directory gives you", lead: true, cell: (r) => <span className="font-medium">{r.capability}</span> },
  { key: "equivalent", header: "Privinux equivalent", cell: (r) => r.equivalent },
  { key: "status", header: "Status", cell: (r) => <StatusPill tone={tone[r.status]}>{r.status}</StatusPill> },
];

const sample = `$ ssh-keygen -L -f id_ed25519-cert.pub
id_ed25519-cert.pub:
        Type: ssh-ed25519-cert-v01@openssh.com user certificate
        Principals:
                alice
        Valid: from <start> to <end>`;

export default function Landing() {
  return (
    <PublicShell variant="landing">
      <Hero />
      <Problem />
      <HowItWorks />
      <Equivalents />
      <SelfHosted />
      <FinalCta />
    </PublicShell>
  );
}

/** Shared section frame: 1120px container, 32/48/64px vertical padding, hairline between sections. */
function Section({ id, children, first }: { id?: string; children: React.ReactNode; first?: boolean }) {
  return (
    <section id={id} className={first ? undefined : "border-t border-border"}>
      <div className="mx-auto max-w-landing px-4 py-8 sm:px-6 sm:py-12 lg:px-8 lg:py-16">{children}</div>
    </section>
  );
}

function Hero() {
  return (
    <section>
      <div className="mx-auto grid max-w-landing gap-8 px-4 py-8 sm:px-6 sm:py-12 md:grid-cols-12 md:items-start lg:gap-12 lg:px-8 lg:py-16">
        <div className="flex flex-col gap-6 md:col-span-7">
          <h1 className="font-serif text-display text-ink">Identity for Linux, without Active Directory.</h1>
          <p className="max-w-[52ch] text-body-lg text-ink-muted">
            Privinux is a self-hosted, source-available identity and privileged access platform. It works with the directory you already run.
          </p>
          <div className="flex flex-col gap-2 sm:flex-row">
            <ExternalLinkButton variant="primary" href={site.deployUrl} rel="noreferrer" stackOnMobile>
              Deploy self-hosted
            </ExternalLinkButton>
            <LinkButton to="/login" variant="secondary" stackOnMobile>
              Sign in
            </LinkButton>
          </div>
        </div>
        <div className="min-w-0 md:col-span-5">
          <CodeBlock variant="terminal" label="Example output" value={sample} />
        </div>
      </div>
    </section>
  );
}

function Problem() {
  return (
    <Section>
      <div className="flex max-w-[70ch] flex-col gap-6">
        <h2 className="text-heading-1 text-ink">Linux teams have had no real alternative</h2>
        <p className="text-body-lg text-ink">
          Active Directory is expensive. Organizations that run Linux have had no real alternative for identity and access, so many pay for it
          anyway.
        </p>
        <p className="text-body-lg text-ink">Privinux is built to be that alternative.</p>
      </div>
    </Section>
  );
}

function HowItWorks() {
  return (
    <Section id="how-it-works">
      <div className="flex flex-col gap-6">
        <h2 className="text-heading-1 text-ink">How it works</h2>
        <p className="max-w-[70ch] text-body-lg text-ink-muted">
          Identities come from your directory. Privinux issues certificates and enforces roles. Your hosts trust Privinux.
        </p>
        <div className="flex flex-col items-stretch gap-3 md:flex-row md:items-center">
          <Node title="Your directory" status="Planned" tone="neutral">
            OpenLDAP or another LDAP server
          </Node>
          <Connector />
          <Node title="Privinux" status="Self-hosted" tone="success">
            Identity, MFA, roles, SSH certificate authority, audit
          </Node>
          <Connector />
          <Node title="Your Linux hosts" status="In progress" tone="warning">
            PAM and NSS. sshd trusts the Privinux CA
          </Node>
        </div>
      </div>
    </Section>
  );
}

function Node({ title, status, tone, children }: { title: string; status: string; tone: StatusTone; children: React.ReactNode }) {
  return (
    <Panel className="flex-1 md:min-w-44">
      <div className="flex h-full flex-col items-start gap-3">
        <h3 className="text-heading-2 text-ink">{title}</h3>
        <p className="text-ink-muted">{children}</p>
        <StatusPill tone={tone}>{status}</StatusPill>
      </div>
    </Panel>
  );
}

function Connector() {
  return (
    <span aria-hidden="true" className="flex justify-center text-ink-muted">
      <ArrowDown size={20} strokeWidth={1.5} className="md:hidden" />
      <ArrowRight size={20} strokeWidth={1.5} className="hidden md:block" />
    </span>
  );
}

function Equivalents() {
  return (
    <Section>
      <div className="flex flex-col gap-6">
        <h2 className="text-heading-1 text-ink">What Active Directory gives you, and the Privinux equivalent</h2>
        <Panel flush>
          <DataTable caption="Active Directory capabilities and their Privinux equivalents" columns={columns} rows={rows} rowKey={(r) => r.id} compact={false} />
        </Panel>
        <p className="text-small text-ink-muted">Status reflects the code today. This table is updated as items ship.</p>
      </div>
    </Section>
  );
}

function SelfHosted() {
  return (
    <Section id="self-hosted">
      <div className="flex max-w-[70ch] flex-col gap-6">
        <h2 className="text-heading-1 text-ink">Self-hosted and source-available</h2>
        <ul className="m-0 flex list-none flex-col gap-3 p-0 text-body-lg text-ink">
          <li>Business Source License 1.1, free for organizations under 500 employees.</li>
          <li>Runs on your servers or on Kubernetes.</li>
          <li>Your data stays in your PostgreSQL.</li>
          <li>Bring the directory you already have.</li>
        </ul>
      </div>
    </Section>
  );
}

function FinalCta() {
  return (
    <Section>
      <div className="flex flex-col gap-6 md:flex-row md:items-center md:justify-between">
        <p className="text-heading-2 text-ink">Run it on your own infrastructure.</p>
        <div className="flex flex-col gap-2 sm:flex-row">
          <ExternalLinkButton variant="primary" href={site.deployUrl} rel="noreferrer" stackOnMobile>
            Deploy self-hosted
          </ExternalLinkButton>
          {site.docsUrl ? (
            <ExternalLinkButton variant="secondary" href={site.docsUrl} stackOnMobile>
              Read docs
            </ExternalLinkButton>
          ) : null}
        </div>
      </div>
    </Section>
  );
}
