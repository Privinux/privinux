import { AlertDialog } from "@base-ui/react/alert-dialog";
import { Dialog as BaseDialog } from "@base-ui/react/dialog";
import type { ReactNode } from "react";
import { Button } from "~/components/button";

/** Shared styling for the scrim and the floating popup. Level 2 elevation. */
export const overlayBackdrop =
  "fixed inset-0 z-40 bg-scrim transition-opacity duration-200 data-[starting-style]:opacity-0 data-[ending-style]:opacity-0";

const popup =
  "fixed left-1/2 top-1/2 z-50 w-[calc(100vw-2rem)] max-w-120 -translate-x-1/2 -translate-y-1/2 rounded-lg " +
  "border border-border bg-surface p-6 shadow-overlay transition-[opacity,translate] duration-200 " +
  "data-[starting-style]:opacity-0 data-[ending-style]:opacity-0 max-h-[calc(100dvh-2rem)] overflow-y-auto";

type DialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  children: ReactNode;
};

/** Focus-trapped dialog for details that should not leave the page. */
export function Dialog({ open, onOpenChange, title, description, children }: DialogProps) {
  return (
    <BaseDialog.Root open={open} onOpenChange={onOpenChange}>
      <BaseDialog.Portal>
        <BaseDialog.Backdrop className={overlayBackdrop} />
        <BaseDialog.Popup className={popup}>
          <BaseDialog.Title className="text-heading-2 text-ink">{title}</BaseDialog.Title>
          {description ? <BaseDialog.Description className="mt-1 text-ink-muted">{description}</BaseDialog.Description> : null}
          <div className="mt-4">{children}</div>
          <div className="mt-6 flex justify-end">
            <BaseDialog.Close render={<Button variant="secondary" />}>Close</BaseDialog.Close>
          </div>
        </BaseDialog.Popup>
      </BaseDialog.Portal>
    </BaseDialog.Root>
  );
}

type ConfirmDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  /** One sentence that states the consequence. */
  description: string;
  confirmLabel: string;
  onConfirm: () => void;
  /** Use for destructive actions. */
  danger?: boolean;
  loading?: boolean;
  loadingLabel?: string;
};

/**
 * Confirmation with a fixed layout. Initial focus goes to Cancel, the least
 * destructive control. Specified now, built with its second use.
 */
export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  onConfirm,
  danger,
  loading,
  loadingLabel,
}: ConfirmDialogProps) {
  return (
    <AlertDialog.Root open={open} onOpenChange={onOpenChange}>
      <AlertDialog.Portal>
        <AlertDialog.Backdrop className={overlayBackdrop} />
        <AlertDialog.Popup className={popup}>
          <AlertDialog.Title className="text-heading-2 text-ink">{title}</AlertDialog.Title>
          <AlertDialog.Description className="mt-1 text-ink-muted">{description}</AlertDialog.Description>
          <div className="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <AlertDialog.Close render={<Button variant="secondary" />}>Cancel</AlertDialog.Close>
            <Button variant={danger ? "danger" : "primary"} onClick={onConfirm} loading={loading} loadingLabel={loadingLabel}>
              {confirmLabel}
            </Button>
          </div>
        </AlertDialog.Popup>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}
