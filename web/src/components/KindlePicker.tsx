import * as Dialog from "@radix-ui/react-dialog";
import { useState } from "react";
import { Send, X } from "lucide-react";
import { useT, type KindleDevice } from "../api";
import { useDialogFocus } from "./ConfirmDialog";
import { Button } from "./ui/button";

export function KindlePicker({
  devices,
  onSend,
  onClose,
}: {
  devices: KindleDevice[];
  onSend: (ids: string[]) => void;
  onClose: () => void;
}) {
  const t = useT();
  const [selected, setSelected] = useState(() =>
    devices.filter((d) => d.default).map((d) => d.id),
  );
  const { initialFocus, ...focusHandlers } = useDialogFocus(onClose);
  return (
    <Dialog.Root open onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" style={{ zIndex: 51 }} />
        <Dialog.Content
          className="modal-center modal-compact"
          style={{ zIndex: 52 }}
          {...focusHandlers}
          onKeyDown={(event) => {
            // Escape closes the picker without dismissing the book underneath.
            event.stopPropagation();
            focusHandlers.onKeyDown(event);
          }}
        >
          <Dialog.Close className="close-btn" aria-label={t("Close", "关闭")}>
            <X size={18} aria-hidden="true" />
          </Dialog.Close>
          <Dialog.Title className="pr-6 text-[17px] font-semibold text-[var(--text-strong)]">
            {t("Send to Kindle", "发送到 Kindle")}
          </Dialog.Title>
          <Dialog.Description className="mt-1 text-sm text-[var(--muted)]">
            {t("Choose one or more devices.", "请选择一台或多台设备。")}
          </Dialog.Description>
          <div className="mt-3 flex flex-wrap items-center justify-between gap-1">
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => setSelected(devices.map((d) => d.id))}
            >
              {t("Select all", "全选")}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => setSelected([])}
            >
              {t("Clear selection", "清空选择")}
            </Button>
          </div>
          <div className="mt-1 grid max-h-[45dvh] overflow-y-auto overscroll-contain">
            {devices.map((d) => (
              <label
                key={d.id}
                className="grid-cols-[auto_1fr] cursor-pointer items-center gap-3 border-t border-[var(--line)] p-3 hover:bg-[var(--soft)]"
              >
                <input
                  type="checkbox"
                  className="shrink-0"
                  checked={selected.includes(d.id)}
                  onChange={(e) =>
                    setSelected(
                      e.target.checked
                        ? [...selected, d.id]
                        : selected.filter((id) => id !== d.id),
                    )
                  }
                />
                <span className="wrap-anywhere">
                  {d.name}
                  <small className="block font-normal text-[var(--muted)]">
                    {d.email}
                  </small>
                </span>
              </label>
            ))}
          </div>
          <div className="mt-5 flex flex-wrap justify-end gap-2">
            <Button
              ref={initialFocus}
              type="button"
              variant="outline"
              onClick={onClose}
            >
              {t("Cancel", "取消")}
            </Button>
            <Button
              type="button"
              disabled={!selected.length}
              onClick={() => onSend(selected)}
            >
              <Send size={15} aria-hidden="true" />
              {t(`Send (${selected.length})`, `发送（${selected.length}）`)}
            </Button>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
