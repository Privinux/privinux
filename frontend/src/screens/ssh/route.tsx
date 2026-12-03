import { useEffect, useRef, useState } from "react";
import { Form, useActionData, useNavigation } from "react-router";
import { Button } from "~/components/button";
import { CodeBlock } from "~/components/code-block";
import { Field, Textarea } from "~/components/field";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { StatusPill } from "~/components/status-pill";
import { toast } from "~/components/toast";
import { api, ApiError } from "~/lib/api";
import { checkPublicKey, readCertificate, SUPPORTED_KEY_TYPES, type KeyCheck } from "~/lib/ssh";
import { formatLocal, formatRemaining, formatUtc } from "~/lib/time";
import { useNow } from "~/hooks/use-now";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "SSH certificates · Privinux" }];

type ActionResult = { error?: string; certificate?: string; issuedAt?: number };

function keyMessage(check: KeyCheck): string | null {
  if (check.status === "private-key") {
    return "This looks like a private key. Paste the public key from the .pub file instead, and never share a private key.";
  }
  if (check.status === "unknown") {
    return `Key type not recognized. Supported types: ${SUPPORTED_KEY_TYPES.join(", ")}.`;
  }
  return null;
}

export async function clientAction({ request }: Route.ClientActionArgs): Promise<ActionResult> {
  const publicKey = String((await request.formData()).get("public_key") ?? "").trim();
  const check = checkPublicKey(publicKey);
  if (check.status === "empty") return { error: "Paste your public key." };
  const message = keyMessage(check);
  if (message) return { error: message };

  try {
    const { certificate } = await api.requestCertificate(publicKey);
    toast.success("Certificate issued.");
    return { certificate, issuedAt: Date.now() };
  } catch (e) {
    return { error: e instanceof ApiError || e instanceof Error ? e.message : "Could not issue a certificate." };
  }
}

export default function Ssh() {
  const result = useActionData<typeof clientAction>() as ActionResult | undefined;
  const busy = useNavigation().state !== "idle";
  const [key, setKey] = useState("");
  const [debounced, setDebounced] = useState("");
  const textarea = useRef<HTMLTextAreaElement>(null);
  const resultTitle = useRef<HTMLHeadingElement>(null);

  // The key-type check runs as you type, debounced by about 200 ms.
  useEffect(() => {
    const id = setTimeout(() => setDebounced(key), 200);
    return () => clearTimeout(id);
  }, [key]);

  const check = checkPublicKey(debounced);
  const liveError = keyMessage(check);
  const error = liveError ?? result?.error;

  // After a failed submit focus the key. After success, show the certificate.
  useEffect(() => {
    if (result?.certificate) {
      resultTitle.current?.scrollIntoView({ block: "start" });
      resultTitle.current?.focus();
    } else if (result?.error) {
      textarea.current?.focus();
    }
  }, [result]);

  return (
    <>
      <PageHeader title="SSH certificates" description="Request a signed certificate for your public key." />

      <div className="flex flex-col gap-6">
        <Panel form title="Public key">
          <Form method="post" aria-busy={busy} className="flex flex-col gap-4">
            <Field
              label="Paste the contents of your .pub file"
              hint={check.status === "ok" ? undefined : "For example, the output of cat ~/.ssh/id_ed25519.pub"}
              error={error ? `Error: ${error}` : undefined}
            >
              {(c) => (
                <Textarea
                  {...c}
                  ref={textarea}
                  name="public_key"
                  rows={5}
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                  readOnly={busy}
                  spellCheck={false}
                  autoCapitalize="none"
                  autoCorrect="off"
                  className="font-mono text-mono"
                  placeholder="ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA…"
                />
              )}
            </Field>
            {check.status === "ok" ? (
              <p className="flex items-center gap-2 text-small text-ink-muted">
                <StatusPill tone="success">{check.keyType}</StatusPill>
                Key type recognized
              </p>
            ) : null}
            <div>
              <Button type="submit" variant="primary" loading={busy} loadingLabel="Requesting…" stackOnMobile>
                Request certificate
              </Button>
            </div>
          </Form>
        </Panel>

        {result?.certificate ? <CertificateResult certificate={result.certificate} titleRef={resultTitle} /> : null}
      </div>
    </>
  );
}

function CertificateResult({ certificate, titleRef }: { certificate: string; titleRef: React.RefObject<HTMLHeadingElement | null> }) {
  const now = useNow();
  const details = readCertificate(certificate);
  const expires = details?.validBefore ?? null;
  const remaining = expires ? expires.getTime() - now : null;

  let pill: React.ReactNode = null;
  if (remaining !== null) {
    if (remaining <= 0) pill = <StatusPill tone="danger">Expired</StatusPill>;
    else if (remaining < 3_600_000) pill = <StatusPill tone="warning">{`Expires in ${formatRemaining(remaining)}`}</StatusPill>;
    else pill = <StatusPill tone="success">{`Valid · expires in ${formatRemaining(remaining)}`}</StatusPill>;
  }

  return (
    <section aria-labelledby="certificate-title" className="w-full max-w-console rounded-lg border border-border bg-surface p-4 sm:p-6">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
        <h2 id="certificate-title" ref={titleRef} tabIndex={-1} className="text-heading-2 text-ink outline-none">
          Certificate
        </h2>
        {pill}
      </div>

      {details ? (
        <dl className="m-0 mb-4 grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-[auto_1fr]">
          <Pair label="Principal" value={details.principals.length ? details.principals.join(", ") : "None"} />
          {details.validAfter ? <Pair label="Valid from" value={<Time date={details.validAfter} />} /> : null}
          {details.validBefore ? <Pair label="Valid until" value={<Time date={details.validBefore} />} /> : null}
        </dl>
      ) : null}

      <CodeBlock variant="multiline" label="SSH certificate" value={certificate.trim()} downloadName="privinux-cert.pub" />
      <p className="mt-3 text-small text-ink-muted">
        Save it next to your private key as <code>&lt;key name&gt;-cert.pub</code>, for example <code>id_ed25519-cert.pub</code>.
      </p>
    </section>
  );
}

function Pair({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="contents">
      <dt className="text-ink-muted">{label}</dt>
      <dd className="m-0 text-ink">{value}</dd>
    </div>
  );
}

/** Local time, with UTC on hover and keyboard focus. */
function Time({ date }: { date: Date }) {
  return (
    <time dateTime={date.toISOString()} title={formatUtc(date)} tabIndex={0} className="rounded-sm">
      {formatLocal(date)}
    </time>
  );
}
