import { useRef } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import { AlertTriangle, LoaderCircle, X } from "lucide-react";
import { useT } from "../api";
import { Button } from "./ui/button";

// Controlled dialogs have no Radix Trigger to receive focus on dismissal.
export function useDialogFocus(dismiss: () => void) {
  const opener = useRef<HTMLElement | null>(null);
  const initialFocus = useRef<HTMLButtonElement>(null);
  return {
    initialFocus,
    // Radix can still route Escape to the previous layer just after focus
    // moves. Let the dialog containing the focused control handle it.
    onEscapeKeyDown(event: KeyboardEvent) {
      if (
        event.target instanceof Element &&
        event.target.closest('[role="dialog"]')
      )
        event.preventDefault();
    },
    onKeyDown(event: React.KeyboardEvent) {
      if (
        event.key === "Escape" &&
        !event.nativeEvent.isComposing &&
        event.nativeEvent.keyCode !== 229
      ) {
        event.preventDefault();
        dismiss();
      }
    },
    onOpenAutoFocus(event: Event) {
      const active = document.activeElement;
      opener.current = active instanceof HTMLElement ? active : null;
      if (initialFocus.current && !initialFocus.current.disabled) {
        event.preventDefault();
        initialFocus.current.focus();
      }
    },
    onCloseAutoFocus(event: Event) {
      event.preventDefault();
      if (
        document.activeElement === document.body &&
        opener.current?.isConnected
      ) {
        opener.current.focus();
      }
    },
  };
}

export function ConfirmDialog({
  open,
  title,
  description,
  confirmLabel,
  danger = true,
  busy = false,
  onConfirm,
  onClose,
}: {
  open: boolean;
  title: string;
  description: string;
  confirmLabel: string;
  danger?: boolean;
  busy?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const dismiss = () => {
    if (!busy) onClose();
  };
  const { initialFocus, ...focusHandlers } = useDialogFocus(dismiss);
  if (!open) return null;
  return (
    <Dialog.Root open onOpenChange={(v) => !v && dismiss()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content
          className="modal-center modal-compact"
          {...focusHandlers}
        >
          <Dialog.Close
            className="close-btn"
            aria-label={t("Close", "关闭")}
            disabled={busy}
          >
            <X size={18} aria-hidden="true" />
          </Dialog.Close>
          <div className="flex items-start gap-3">
            <AlertTriangle
              size={20}
              aria-hidden="true"
              className={
                danger
                  ? "mt-0.5 text-[var(--danger)]"
                  : "mt-0.5 text-[var(--accent)]"
              }
            />
            <div className="min-w-0 flex-1 wrap-anywhere">
              <Dialog.Title className="text-[17px] font-semibold text-[var(--text-strong)]">
                {title}
              </Dialog.Title>
              <Dialog.Description className="mt-1.5 text-sm text-[var(--muted)]">
                {description}
              </Dialog.Description>
            </div>
          </div>
          <div className="mt-6 flex flex-wrap justify-end gap-2">
            <Button
              ref={initialFocus}
              type="button"
              variant="outline"
              disabled={busy}
              onClick={onClose}
            >
              {t("Cancel", "取消")}
            </Button>
            <Button
              type="button"
              variant={danger ? "danger" : "default"}
              disabled={busy}
              onClick={onConfirm}
            >
              {busy && (
                <LoaderCircle
                  size={15}
                  className="animate-spin"
                  aria-hidden="true"
                />
              )}
              {confirmLabel}
            </Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
