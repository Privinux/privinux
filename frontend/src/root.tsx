import { isRouteErrorResponse, Links, Meta, Outlet, Scripts, ScrollRestoration } from "react-router";
import "@fontsource/ibm-plex-mono/latin-400.css";
import "@fontsource/ibm-plex-sans/latin-400.css";
import "@fontsource/ibm-plex-sans/latin-500.css";
import "@fontsource/ibm-plex-sans/latin-600.css";
import "@fontsource/source-serif-4/latin-500.css";
import "~/styles/base.css";
import { Button, LinkButton } from "~/components/button";
import { EmptyState } from "~/components/empty-state";
import { ToastRegion } from "~/components/toast";
import type { Route } from "./+types/root";

export function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="theme-color" content="#fafaf8" />
        <link rel="icon" href="/favicon.svg" type="image/svg+xml" />
        <Meta />
        <Links />
      </head>
      <body>
        {children}
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function Root() {
  return (
    <ToastRegion>
      <Outlet />
    </ToastRegion>
  );
}

/** Shown only while the very first route loads in the browser. */
export function HydrateFallback() {
  return (
    <p role="status" className="p-6 text-ink-muted">
      Loading…
    </p>
  );
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  const notFound = isRouteErrorResponse(error) && error.status === 404;
  return (
    <main className="mx-auto max-w-form px-4 py-16">
      <EmptyState
        error
        title={notFound ? "Page not found" : "Something went wrong"}
        action={
          notFound ? (
            <LinkButton to="/" variant="secondary">
              Go to the start page
            </LinkButton>
          ) : (
            <Button variant="secondary" onClick={() => window.location.reload()}>
              Reload
            </Button>
          )
        }
      >
        {notFound ? "This address does not exist in Privinux." : "The page could not be shown. Reload to try again."}
      </EmptyState>
    </main>
  );
}
