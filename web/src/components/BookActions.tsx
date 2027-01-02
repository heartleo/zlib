import { useMutation, useMutationState, useQuery } from "@tanstack/react-query";
import { Download, HardDrive, LoaderCircle } from "lucide-react";
import { Link, useLocation } from "react-router-dom";
import { useState } from "react";
import {
  api,
  client,
  handle,
  msg,
  request,
  toast,
  ui,
  useT,
  type Book,
  type Settings,
} from "../api";
import { attachmentName, saveToDevice } from "../lib/browserDownload";
import { DeliveryButtons, useDelivery, type Delivery } from "./DeliveryButtons";
import { Button } from "./ui/button";

type Action = { target: "browser" } | { target: "server" } | Delivery;
type Copy = { path: string; filename: string };

export function forgetCopy(path: string) {
  client.setQueriesData<Copy | null>({ queryKey: ["saved-copy"] }, (old) =>
    old?.path === path ? null : old,
  );
}

export function BookActions({ book, s }: { book: Book; s: Settings }) {
  const t = useT();
  const deliver = useDelivery();
  const location = useLocation();
  const [progress, setProgress] = useState(0);
  const mutationKey = ["book-transfer", book.id];
  const copyKey = ["saved-copy", book.id];
  const { data: copy } = useQuery<Copy | null>({
    queryKey: copyKey,
    enabled: false,
    initialData: null,
  });
  const [busy] = useMutationState({
    filters: { mutationKey, status: "pending" },
    select: (entry) => (entry.state.variables as Action).target,
  });
  const transfer = useMutation({
    mutationKey,
    retry: false,
    async mutationFn(action: Action) {
      const { target } = action;
      const url = "download/" + encodeURIComponent(book.id);
      if (target === "browser") {
        const response = copy
          ? await request(
              "files/download?path=" + encodeURIComponent(copy.path),
            )
          : await request(url, { target });
        const result = await saveToDevice(
          response,
          copy?.filename || attachmentName(response.headers),
          setProgress,
        );
        if (result === "canceled") return;
        toast(
          result === "saved"
            ? t("Saved to this device", "已下载到本地")
            : t("Download started", "已开始下载"),
        );
      } else if (target === "server") {
        const file = await api<Copy>(url, { target });
        client.setQueryData(copyKey, file);
        client.invalidateQueries({ queryKey: ["files"] });
        toast(t("Downloaded to server", "已下载到服务器"));
      } else {
        return deliver(copy || { download: url }, action);
      }
    },
    onError(error) {
      if (copy && error.message === "not_found") forgetCopy(copy.path);
      handle(error);
    },
    onSettled() {
      if (copy) return;
      // Upstream quota can be spent before a delivery failure.
      client.invalidateQueries({ queryKey: ["profile"] });
      client.invalidateQueries({
        predicate: (q) => String(q.queryKey[0]).startsWith("books/history"),
      });
    },
  });
  function start(action: Action) {
    if (client.isMutating({ mutationKey })) return;
    setProgress(0);
    transfer.mutate(action);
  }
  return (
    <div className="detail-actions">
      <div className="detail-primary">
        <Button
          type="button"
          disabled={!!busy}
          onClick={() => start({ target: "browser" })}
        >
          {busy === "browser" ? (
            <LoaderCircle
              size={16}
              className="animate-spin"
              aria-hidden="true"
            />
          ) : (
            <Download size={16} aria-hidden="true" />
          )}
          {busy === "browser"
            ? t("Downloading…", "下载中…") +
              (progress ? " " + progress + "%" : "")
            : t("Download to device", "下载到本地")}
        </Button>
        {!copy && (
          <Button
            type="button"
            variant="outline"
            disabled={!!busy}
            onClick={() => start({ target: "server" })}
          >
            {busy === "server" ? (
              <LoaderCircle
                size={15}
                className="animate-spin"
                aria-hidden="true"
              />
            ) : (
              <HardDrive size={15} aria-hidden="true" />
            )}
            {busy === "server"
              ? t("Downloading…", "下载中…")
              : t("Download to server", "下载到服务器")}
          </Button>
        )}
      </div>
      <div className="detail-delivery">
        <DeliveryButtons
          s={s}
          extension={copy?.path.split(".").pop() || book.extension}
          busy={!!busy}
          sending={busy}
          onSend={start}
          onSetup={() => ui.setState({ resume: { key: location.key, book } })}
        />
      </div>
      {copy ? (
        <div className="saved-copy">
          <Link to="/files" state={{ path: copy.path }}>
            <HardDrive size={15} aria-hidden="true" />
            <span>{copy.path}</span>
          </Link>
          <small>
            {t(
              "Downloads and sends use this copy without spending quota.",
              "下载和发送将使用此副本，不再消耗额度。",
            )}
          </small>
        </div>
      ) : (
        <small className="quota-hint">
          {t(
            "Downloading or sending this book uses your daily quota.",
            "下载或发送这本书会消耗今日下载额度。",
          )}
        </small>
      )}
      {transfer.data && (
        <p className="wrap-anywhere" role="alert">
          {transfer.data}
        </p>
      )}
      {transfer.error && <p role="alert">{msg(transfer.error.message)}</p>}
    </div>
  );
}
