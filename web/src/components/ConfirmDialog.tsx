import * as Dialog from "@radix-ui/react-dialog";
import { AlertTriangle, LoaderCircle, X } from "lucide-react";
import { useT } from "../api";
import { Button } from "./ui/button";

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
  if (!open) return null;
  return (
    <Dialog.Root open onOpenChange={(v) => !v && !busy && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content className="modal-center modal-compact">
          <Dialog.Close
            className="close-btn"
            aria-label={t("Close", "关闭")}
            disabled={busy}
          >
            <X size={18} aria-hidden="true" />
          </Dialog.Close>
          <div className="flex items-start gap-3">
            <div
              className="page-icon"
              style={
                danger
                  ? {
                      background: "var(--danger-tint)",
                      borderColor: "var(--danger-border)",
                      color: "var(--danger)",
                    }
                  : undefined
              }
            >
              <AlertTriangle size={18} aria-hidden="true" />
            </div>
            <div className="min-w-0 flex-1">
              <Dialog.Title className="text-[17px] font-semibold text-[var(--text-strong)]">
                {title}
              </Dialog.Title>
              <Dialog.Description className="mt-1.5 text-sm text-[var(--muted)]">
                {description}
              </Dialog.Description>
            </div>
          </div>
          <div className="mt-6 flex justify-end gap-2">
            <Button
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
