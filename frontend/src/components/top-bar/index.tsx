import { Menu } from "lucide-react";
import { Link } from "react-router";
import { LinkButton } from "~/components/button";
import { site } from "~/lib/site";

export function Wordmark({ to = "/" }: { to?: string }) {
  return (
    <Link to={to} className="text-heading-2 font-semibold text-ink no-underline hover:no-underline">
      {site.name}
    </Link>
  );
}

/** Mobile-only console header: wordmark and menu button. */
export function ConsoleTopBar({ onMenu, menuOpen }: { onMenu: () => void; menuOpen: boolean }) {
  return (
    <div className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-border bg-page px-4 sm:hidden">
      <Wordmark to="/overview" />
      <button
        type="button"
        onClick={onMenu}
        aria-expanded={menuOpen}
        aria-controls="console-drawer"
        className="flex size-11 items-center justify-center rounded-md text-ink hover:bg-surface-subtle"
      >
        <Menu size={20} strokeWidth={1.5} aria-hidden="true" />
        <span className="sr-only">Menu</span>
      </button>
    </div>
  );
}

const landingLinks = [
  { href: "/#how-it-works", label: "How it works" },
  { href: "/#self-hosted", label: "Self-hosting" },
  { href: site.repoUrl, label: "GitHub", external: true },
];

/**
 * Public header. "landing" carries the page links and works without
 * JavaScript: on mobile the menu is a native <details>. "minimal" is the
 * wordmark only, for sign-in and register.
 */
export function PublicHeader({ variant }: { variant: "landing" | "minimal" }) {
  if (variant === "minimal") {
    return (
      <header className="mx-auto flex h-16 w-full max-w-landing items-center px-4 sm:px-6 lg:px-8">
        <Wordmark />
      </header>
    );
  }

  return (
    <header className="border-b border-border bg-page">
      <div className="mx-auto flex h-16 max-w-landing items-center justify-between px-4 sm:px-6 lg:px-8">
        <Wordmark />

        <nav aria-label="Primary" className="hidden items-center gap-6 md:flex">
          {landingLinks.map((l) => (
            <a key={l.label} href={l.href} className="text-body text-ink-muted no-underline hover:text-ink hover:no-underline" {...(l.external ? { rel: "noreferrer" } : {})}>
              {l.label}
            </a>
          ))}
          <LinkButton to="/login" variant="secondary">
            Sign in
          </LinkButton>
        </nav>

        <details className="group relative md:hidden">
          <summary className="flex size-11 cursor-pointer list-none items-center justify-center rounded-md text-ink hover:bg-surface-subtle [&::-webkit-details-marker]:hidden">
            <Menu size={20} strokeWidth={1.5} aria-hidden="true" />
            <span className="sr-only">Menu</span>
          </summary>
          <nav
            aria-label="Primary"
            className="absolute right-0 top-12 z-30 flex w-64 flex-col rounded-lg border border-border bg-surface p-2 shadow-float"
          >
            {landingLinks.map((l) => (
              <a key={l.label} href={l.href} className="flex min-h-11 items-center rounded-md px-3 text-body text-ink no-underline hover:bg-surface-subtle hover:no-underline" {...(l.external ? { rel: "noreferrer" } : {})}>
                {l.label}
              </a>
            ))}
            <LinkButton to="/login" variant="secondary" className="mt-2 min-h-11">
              Sign in
            </LinkButton>
          </nav>
        </details>
      </div>
    </header>
  );
}

export function PublicFooter({ minimal }: { minimal?: boolean }) {
  return (
    <footer className="border-t border-border">
      <div className="mx-auto flex max-w-landing flex-wrap items-center gap-x-6 gap-y-2 px-4 py-6 text-small text-ink-muted sm:px-6 lg:px-8">
        <a href={site.licenseUrl} rel="noreferrer" className="text-ink-muted">
          Apache 2.0
        </a>
        {minimal ? null : (
          <>
            <a href={site.repoUrl} rel="noreferrer" className="text-ink-muted">
              GitHub
            </a>
            {site.docsUrl ? (
              <a href={site.docsUrl} className="text-ink-muted">
                Docs
              </a>
            ) : null}
          </>
        )}
      </div>
    </footer>
  );
}
