import { useEffect, useRef, useState } from "react";
import { Button, LinkButton } from "~/components/button";
import { CodeBlock } from "~/components/code-block";
import { Field, Input } from "~/components/field";
import { PageHeader } from "~/components/page-header";
import { Panel } from "~/components/panel";
import { Stepper } from "~/components/stepper";
import { toast } from "~/components/toast";
import { api, ApiError } from "~/lib/api";
import type { Route } from "./+types/route";

export const meta: Route.MetaFunction = () => [{ title: "Multi-factor authentication · Privinux" }];

const steps = [{ label: "Generate" }, { label: "Add to authenticator" }, { label: "Verify" }];

type Secret = { secret: string; url: string };

export default function Mfa() {
  const [step, setStep] = useState(0);
  const [secret, setSecret] = useState<Secret | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [codeError, setCodeError] = useState<string | undefined>();
  const [code, setCode] = useState("");
  const title = useRef<HTMLHeadingElement>(null);
  const codeInput = useRef<HTMLInputElement>(null);

  // Move focus to the step title when the step changes, so the change is announced.
  useEffect(() => {
    if (step > 0) title.current?.focus();
  }, [step]);

  async function generate() {
    setBusy(true);
    setError(null);
    try {
      setSecret(await api.enableMfa());
      setStep(1);
    } catch (e) {
      setError(e instanceof ApiError || e instanceof Error ? e.message : "Could not generate a secret.");
    } finally {
      setBusy(false);
    }
  }

  async function verify(e: React.FormEvent) {
    e.preventDefault();
    if (!secret) return;
    const trimmed = code.replace(/\s+/g, "");
    if (!/^\d{6}$/.test(trimmed)) {
      setCodeError("Error: Enter the 6-digit code from your app.");
      codeInput.current?.focus();
      return;
    }
    setBusy(true);
    setCodeError(undefined);
    try {
      await api.verifyMfa(trimmed, secret.secret);
      toast.success("Multi-factor authentication enabled.");
      setStep(3);
    } catch (err) {
      setCodeError(
        err instanceof ApiError && err.status === 401
          ? "Error: That code is not valid. Check the code in your app and try again."
          : `Error: ${err instanceof Error ? err.message : "Could not verify the code."}`,
      );
      codeInput.current?.focus();
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <PageHeader title="Multi-factor authentication" description="Add an authenticator app to your account." />

      <div className="flex flex-col gap-6">
        <Stepper steps={steps} current={step} />

        {step === 0 ? (
          <Panel form title="Generate a secret">
            <div className="flex flex-col items-start gap-4">
              <p className="text-ink-muted">
                Multi-factor authentication adds a 6-digit code from an authenticator app to your account. You need an authenticator app
                on your phone or computer, such as any app that supports time-based codes (TOTP).
              </p>
              {error ? (
                <p role="alert" className="text-danger">
                  Error: {error}
                </p>
              ) : null}
              <Button variant="primary" onClick={generate} loading={busy} loadingLabel="Generating…" stackOnMobile>
                Generate secret
              </Button>
            </div>
          </Panel>
        ) : null}

        {step === 1 && secret ? (
          <Panel form title="Add the secret to your authenticator app" titleRef={title}>
            <div className="flex flex-col gap-4">
              <div className="flex flex-col gap-6 sm:flex-row">
                <QrCode value={secret.url} />
                <div className="flex min-w-0 flex-1 flex-col gap-3">
                  <p className="text-ink-muted">Scan the QR code with any authenticator app that supports time-based codes (TOTP).</p>
                  <p className="text-ink-muted">Or enter this secret manually:</p>
                  <CodeBlock label="Authenticator secret" value={secret.secret} />
                </div>
              </div>
              <p className="text-small text-ink-muted">If you leave this page, you will need to generate a new secret.</p>
              <div className="flex flex-col gap-2 sm:flex-row">
                <Button variant="primary" onClick={() => setStep(2)} stackOnMobile>
                  Continue
                </Button>
                <Button variant="secondary" onClick={() => setStep(0)} stackOnMobile>
                  Back
                </Button>
              </div>
            </div>
          </Panel>
        ) : null}

        {step === 2 && secret ? (
          <Panel form title="Enter the 6-digit code" titleRef={title}>
            <form onSubmit={verify} aria-busy={busy} className="flex flex-col gap-4">
              <Field label="Verification code" error={codeError}>
                {(c) => (
                  <Input
                    {...c}
                    ref={codeInput}
                    name="code"
                    value={code}
                    onChange={(e) => setCode(e.target.value)}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    maxLength={7}
                    autoFocus
                    className="font-mono text-mono sm:max-w-48"
                  />
                )}
              </Field>
              <div className="flex flex-col gap-2 sm:flex-row">
                <Button type="submit" variant="primary" loading={busy} loadingLabel="Verifying…" stackOnMobile>
                  Verify and enable MFA
                </Button>
                <Button variant="secondary" onClick={() => setStep(1)} stackOnMobile>
                  Back
                </Button>
              </div>
            </form>
          </Panel>
        ) : null}

        {step === 3 ? (
          <Panel form title="Multi-factor authentication enabled" titleRef={title}>
            <div className="flex flex-col items-start gap-4">
              <p className="text-ink-muted">Privinux does not ask for this code at sign-in yet.</p>
              <LinkButton to="/overview" variant="secondary" stackOnMobile>
                Back to overview
              </LinkButton>
            </div>
          </Panel>
        ) : null}
      </div>
    </>
  );
}

/** Drawn in the browser from the same value as the secret, so they always match. */
function QrCode({ value }: { value: string }) {
  const [src, setSrc] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    import("qrcode").then((QR) =>
      QR.toDataURL(value, { margin: 0, width: 160, errorCorrectionLevel: "M" }).then((url) => {
        if (!cancelled) setSrc(url);
      }),
    );
    return () => {
      cancelled = true;
    };
  }, [value]);

  // 160px code + 16px quiet zone on every side = a 192px white tile.
  return (
    <div className="flex size-48 shrink-0 items-center justify-center self-center rounded-md border border-border bg-white sm:self-start">
      {src ? <img src={src} width={160} height={160} alt="QR code for your authenticator app" /> : null}
    </div>
  );
}
