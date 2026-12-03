import { Dialog } from "@base-ui/react/dialog";
import { Tooltip } from "@base-ui/react/tooltip";
import { PanelLeft, X } from "lucide-react";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { useLocation } from "react-router";
import { SidebarNav } from "~/components/navigation";
import { ConsoleTopBar, PublicFooter, PublicHeader, Wordmark } from "~/components/top-bar";
import { overlayBackdrop } from "~/components/dialog";

function SkipLink() {
  return (
    <a href="#main" className="skip-link">
      Skip to content
    </a>
  );
}

/**
 * Console variant: a 240px sidebar on desktop, a 64px icon rail on tablet
 * (expandable to a drawer), and a top bar with a drawer on mobile.
 * One main landmark, one skip link, focus moves to the page title on navigation.
 */
export function ConsoleShell({ username, admin = false, children }: { username: string; admin?: boolean; children: ReactNode }) {
  const [drawerOpen, setDrawerOpen] = useState(false);
  const { pathname } = useLocation();
  const firstRender = useRef(true);

  // Close the drawer after navigating, and move focus to the new page title.
  useEffect(() => {
    setDrawerOpen(false);
    if (firstRender.current) {
      firstRender.current = false;
      return;
    }
    document.getElementById("page-title")?.focus({ preventScroll: false });
  }, [pathname]);

  return (
    <Tooltip.Provider delay={300}>
      <SkipLink />

      {/* Desktop: 240px sidebar */}
      <aside className="fixed inset-y-0 left-0 z-20 hidden w-60 flex-col border-r border-border bg-page p-4 lg:flex">
        <div className="mb-6 px-3">
          <Wordmark to="/overview" />
        </div>
        <SidebarNav variant="full" username={username} admin={admin} />
      </aside>

      {/* Tablet: 64px icon rail */}
      <aside className="fixed inset-y-0 left-0 z-20 hidden w-16 flex-col border-r border-border bg-page px-3 py-4 sm:flex lg:hidden">
        <button
          type="button"
          onClick={() => setDrawerOpen(true)}
          aria-expanded={drawerOpen}
          aria-controls="console-drawer"
          className="mb-4 flex h-9 w-10 items-center justify-center rounded-md text-ink-muted hover:bg-surface-subtle hover:text-ink coarse:h-11"
        >
          <PanelLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          <span className="sr-only">Expand navigation</span>
        </button>
        <SidebarNav variant="rail" username={username} admin={admin} />
      </aside>

      {/* Mobile: top bar */}
      <ConsoleTopBar onMenu={() => setDrawerOpen(true)} menuOpen={drawerOpen} />

      {/* Drawer: the full sidebar as an overlay. Used by the mobile menu and the tablet rail. */}
      <Dialog.Root open={drawerOpen} onOpenChange={setDrawerOpen}>
        <Dialog.Portal>
          <Dialog.Backdrop className={overlayBackdrop} />
          <Dialog.Popup
            id="console-drawer"
            className="fixed inset-y-0 left-0 z-50 flex w-[min(20rem,85vw)] flex-col border-r border-border bg-page p-4 shadow-overlay transition-[translate] duration-200 data-[starting-style]:-translate-x-full data-[ending-style]:-translate-x-full"
          >
            {/* The title names the dialog for screen readers. The wordmark is visual only. */}
            <Dialog.Title className="sr-only">Navigation</Dialog.Title>
            <div className="mb-4 flex items-center justify-between pl-3">
              <span aria-hidden="true" className="text-heading-2 font-semibold text-ink">
                Privinux
              </span>
              <Dialog.Close
                aria-label="Close navigation"
                className="flex size-11 items-center justify-center rounded-md text-ink hover:bg-surface-subtle"
              >
                <X size={20} strokeWidth={1.5} aria-hidden="true" />
              </Dialog.Close>
            </div>
            <SidebarNav variant="drawer" username={username} admin={admin} />
          </Dialog.Popup>
        </Dialog.Portal>
      </Dialog.Root>

      <main id="main" className="sm:pl-16 lg:pl-60">
        <div className="mx-auto max-w-console px-4 py-6 sm:px-6 lg:px-8 lg:py-8">{children}</div>
      </main>
    </Tooltip.Provider>
  );
}

/**
 * Public variant: header and footer around a content area.
 * "landing" has page links, "minimal" is the wordmark only (sign in, register).
 */
export function PublicShell({ variant, children }: { variant: "landing" | "minimal"; children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <SkipLink />
      <PublicHeader variant={variant} />
      <main id="main" className="flex-1">
        {children}
      </main>
      <PublicFooter minimal={variant === "minimal"} />
    </div>
  );
}
