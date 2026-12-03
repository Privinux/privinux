import { Toast as BaseToast } from "@base-ui/react/toast";
import { X } from "lucide-react";

/**
 * One manager for the whole app, so any route action or loader can show a toast
 * without being a component: `toast.success("Certificate issued.")`.
 * Toasts replace success and error text in URLs.
 */
const manager = BaseToast.createToastManager();

export const toast = {
  /** Auto-dismisses after about 6 seconds. Announced politely. */
  success(title: string) {
    manager.add({ title, type: "success", timeout: 6000, priority: "low" });
  },
  /** Stays until dismissed. Announced assertively. */
  error(title: string) {
    manager.add({ title, type: "error", timeout: 0, priority: "high" });
  },
  info(title: string) {
    manager.add({ title, type: "info", timeout: 6000, priority: "low" });
  },
};

function ToastList() {
  const { toasts } = BaseToast.useToastManager();
  return toasts.map((t) => (
    <BaseToast.Root
      key={t.id}
      toast={t}
      className={
        "pointer-events-auto flex items-start gap-3 rounded-lg border bg-surface p-4 text-ink shadow-float " +
        "transition-[opacity,translate] duration-200 data-[starting-style]:translate-y-2 data-[starting-style]:opacity-0 " +
        "data-[ending-style]:opacity-0 " +
        (t.type === "error" ? "border-danger" : "border-border")
      }
    >
      <BaseToast.Content className="min-w-0 flex-1">
        <BaseToast.Title className="text-body font-medium">
          {t.type === "error" ? <span className="text-danger">Error: </span> : null}
          {t.title}
        </BaseToast.Title>
      </BaseToast.Content>
      <BaseToast.Close
        aria-label="Dismiss notification"
        className="-m-2 flex size-9 shrink-0 items-center justify-center rounded-md text-ink-muted hover:bg-surface-subtle coarse:size-11"
      >
        <X size={16} strokeWidth={1.5} aria-hidden="true" />
      </BaseToast.Close>
    </BaseToast.Root>
  ));
}

/** Mount once, near the root. Bottom right on larger screens, full width on mobile. */
export function ToastRegion({ children }: { children: React.ReactNode }) {
  return (
    <BaseToast.Provider toastManager={manager} limit={4}>
      {children}
      <BaseToast.Portal>
        <BaseToast.Viewport className="pointer-events-none fixed inset-x-0 bottom-0 z-60 flex flex-col gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] sm:left-auto sm:w-96">
          <ToastList />
        </BaseToast.Viewport>
      </BaseToast.Portal>
    </BaseToast.Provider>
  );
}
