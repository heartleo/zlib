import { useEffect } from "react";
import { useBlocker } from "react-router-dom";
import { client, ui, useT } from "../api";
import { ConfirmDialog } from "./ConfirmDialog";

// Metadata has independent forms. Resetting one must not dismiss another's guard.
export function useDraft(dirty: boolean) {
  useEffect(() => {
    if (!dirty) return;
    ui.setState((state) => ({ drafts: state.drafts + 1 }));
    return () => ui.setState((state) => ({ drafts: state.drafts - 1 }));
  }, [dirty]);
}

export function DraftGuard({
  signingOut,
  confirmLogout,
  stay,
}: {
  signingOut: boolean;
  confirmLogout: () => void;
  stay: () => void;
}) {
  const t = useT();
  const pending = ui((state) => state.drafts > 0);
  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      pending && currentLocation.pathname !== nextLocation.pathname,
  );
  useEffect(() => {
    if (!pending) return;
    function warn(event: BeforeUnloadEvent) {
      if (!client.getQueryData(["session"])) return;
      event.preventDefault();
      event.returnValue = true;
    }
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [pending]);
  return (
    <ConfirmDialog
      open={signingOut || blocker.state === "blocked"}
      title={t("Discard unsaved changes?", "放弃未保存的更改？")}
      description={t(
        "Your changes on this page will be lost. Cancel to keep editing.",
        "离开此页会丢失未保存的更改。选择取消可继续编辑。",
      )}
      confirmLabel={t("Discard changes", "放弃更改")}
      onClose={() => (signingOut ? stay() : blocker.reset?.())}
      onConfirm={() => (signingOut ? confirmLogout() : blocker.proceed?.())}
    />
  );
}
