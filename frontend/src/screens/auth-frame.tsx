import type { ReactNode } from "react";
import { Link } from "react-router";
import { Panel } from "~/components/panel";

/** The shared frame for sign in and register: one positioning line, one panel, one link. */
export function AuthFrame({
  title,
  children,
  altText,
  altLabel,
  altTo,
}: {
  title: string;
  children: ReactNode;
  altText: string;
  altLabel: string;
  altTo: string;
}) {
  return (
    <div className="mx-auto flex w-full max-w-landing flex-col gap-6 px-4 pb-16 pt-6 sm:px-6 sm:pt-[12vh] lg:px-8">
      <div className="mx-auto flex w-full max-w-auth flex-col gap-6">
        <p className="text-body-lg text-ink-muted">Self-hosted identity and access for Linux.</p>
        <Panel title={title} className="w-full">
          {children}
        </Panel>
        <p className="text-body text-ink-muted">
          {altText} <Link to={altTo}>{altLabel}</Link>
        </p>
      </div>
    </div>
  );
}