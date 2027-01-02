import { Link, useLocation } from "react-router-dom";
import { forgetCopy } from "../components/BookActions";
import { CollectionFilter } from "../components/CollectionFilter";
import { Illustration } from "@/components/Illustration";
import { useMemo, useRef, useState } from "react";
import {
  ChevronLeft,
  ChevronRight,
  Download,
  LoaderCircle,
  Trash2,
} from "lucide-react";
import {
  api,
  client,
  handle,
  language,
  msg,
  toast,
  ui,
  useAPI,
  useT,
  type Settings,
  type ServerFile,
  type ServerFilesResponse,
} from "../api";
import { formatBadgeClass, formatBytes, formatDate } from "../lib/catalog";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { Button } from "../components/ui/button";

import {
  DeliveryButtons,
  kindleReady,
  useDelivery,
  type Delivery,
} from "../components/DeliveryButtons";

const pageSize = 50;
export default function FilesPage({ s }: { s: Settings }) {
  const t = useT();
  const zh = language(ui((st) => st.locale));
  const query = useAPI<ServerFilesResponse>("files");
  const files = query.data?.files || [];

  const { state } = useLocation();
  const [needle, setNeedle] = useState(
    typeof state?.path === "string" ? state.path : "",
  );
  const [format, setFormat] = useState("");
  const [requestedPage, setPage] = useState(1);
  const list = useRef<HTMLDivElement>(null);
  const [busyKey, setBusyKey] = useState("");
  const send = useDelivery();
  const [report, setReport] = useState<{ path: string; message: string }>();
  const [deleteTarget, setDeleteTarget] = useState<ServerFile>();
  const [deleting, setDeleting] = useState(false);

  const formatCounts = useMemo(() => {
    const counts = new Map<string, number>();
    for (const f of files) {
      const ext = (f.extension || "").toUpperCase();
      if (!ext) continue;
      counts.set(ext, (counts.get(ext) || 0) + 1);
    }
    return [...counts.entries()].sort((a, b) => b[1] - a[1]);
  }, [files]);

  const filtered = useMemo(() => {
    const q = needle.trim().toLowerCase();
    return files.filter((f) => {
      if (format && (f.extension || "").toUpperCase() !== format) return false;
      if (!q) return true;
      return f.path.toLowerCase().includes(q);
    });
  }, [files, format, needle]);

  const pages = Math.max(1, Math.ceil(filtered.length / pageSize));
  const page = Math.min(requestedPage, pages);
  const visible = filtered.slice((page - 1) * pageSize, page * pageSize);

  function changePage(next: number) {
    setPage(next);
    list.current?.focus({ preventScroll: true });
    list.current?.scrollIntoView({ block: "start" });
  }

  async function deliver(file: ServerFile, delivery: Delivery) {
    const key = file.path + ":" + delivery.target;
    setBusyKey(key);
    setReport(undefined);
    try {
      const message = await send(file, delivery);
      if (message) setReport({ path: file.path, message });
    } catch (e) {
      handle(e);
    } finally {
      setBusyKey("");
    }
  }

  async function confirmDelete() {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await api("files", { path: deleteTarget.path }, "DELETE");
      forgetCopy(deleteTarget.path);
      toast(t("File deleted", "文件已删除"));
      setDeleteTarget(undefined);
      await client.invalidateQueries({ queryKey: ["files"] });
    } catch (e) {
      handle(e);
    } finally {
      setDeleting(false);
    }
  }

  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <h1>{t("Server library", "服务器书库")}</h1>
          {query.data && (
            <span role="status" className="collection-count tabular">
              {format || needle
                ? t(
                    `${filtered.length} of ${files.length}`,
                    `${filtered.length} / ${files.length} 个文件`,
                  )
                : t(
                    `${files.length} ${files.length === 1 ? "file" : "files"}`,
                    `${files.length} 个文件`,
                  )}
            </span>
          )}
        </div>
      </div>

      <div className="collection-note">
        <span>
          {t(
            "Download or send these copies without using your daily quota.",
            "下载或发送已有副本不会消耗今日下载额度。",
          )}
        </span>
        {!kindleReady(s) && (
          <Link className="more" to="/settings/kindle">
            {t("Set up Kindle", "设置 Kindle")}
          </Link>
        )}
        {!s.weRead && (
          <Link className="more" to="/settings/weread">
            {t("Connect WeRead", "连接微信读书")}
          </Link>
        )}
      </div>
      {files.length > 0 && (
        <CollectionFilter
          label={t("Filter saved files", "筛选已保存文件")}
          placeholder={t("File or folder…", "文件名或目录…")}
          query={needle}
          setQuery={(v) => {
            setNeedle(v);
            setPage(1);
          }}
          format={format}
          setFormat={(v) => {
            setFormat(v);
            setPage(1);
          }}
          counts={formatCounts}
          total={files.length}
        />
      )}

      {query.isLoading ? (
        <div className="empty">
          <LoaderCircle className="animate-spin" aria-hidden="true" />
        </div>
      ) : query.error ? (
        <div className="empty">
          <p>{msg(query.error.message)}</p>
          <Button variant="outline" onClick={() => query.refetch()}>
            {t("Retry", "重试")}
          </Button>
        </div>
      ) : !filtered.length ? (
        <div className="empty">
          <Illustration name="books" />
          <p>
            {files.length === 0
              ? t(
                  "Open a book and choose “Download to server” to keep a copy here.",
                  "打开图书详情并选择“下载到服务器”，副本会出现在这里。",
                )
              : t("No matching files", "未找到匹配的文件")}
          </p>
          {files.length > 0 && (
            <Button
              variant="outline"
              onClick={() => {
                setNeedle("");
                setFormat("");
                setPage(1);
              }}
            >
              {t("Clear filters", "清除筛选")}
            </Button>
          )}
        </div>
      ) : (
        <div className="files-list scroll-mt-24" ref={list} tabIndex={-1}>
          {visible.map((file) => (
            <div className="file-row" key={file.path}>
              <div className="file-row-info">
                <div className="flex items-center gap-2">
                  {file.extension && (
                    <span
                      translate="no"
                      className={`fmt-pill ${formatBadgeClass(file.extension)}`}
                    >
                      {file.extension}
                    </span>
                  )}
                  <span className="file-row-name" title={file.path}>
                    {file.name}
                  </span>
                </div>
                <div className="mt-1 flex flex-wrap items-center gap-3 text-xs text-[var(--muted)] tabular">
                  <span>{file.path}</span>
                  <span>{formatBytes(file.size, zh)}</span>
                  <span>{formatDate(file.mod_time, zh)}</span>
                </div>
                {report?.path === file.path && (
                  <p role="alert" className="wrap-anywhere">
                    {report.message}
                  </p>
                )}
              </div>

              <div className="list-row-actions">
                <Button asChild variant="outline" size="sm">
                  <a
                    href={
                      "/api/v1/files/download?path=" +
                      encodeURIComponent(file.path)
                    }
                    download={file.name}
                  >
                    <Download size={14} aria-hidden="true" />
                    {t("Download to device", "下载到本地")}
                  </a>
                </Button>
                <DeliveryButtons
                  s={s}
                  extension={file.extension}
                  compact
                  busy={!!busyKey}
                  sending={
                    busyKey.startsWith(file.path + ":")
                      ? busyKey.slice(file.path.length + 1)
                      : ""
                  }
                  onSend={(delivery) => deliver(file, delivery)}
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label={t(`Delete ${file.name}`, `删除 ${file.name}`)}
                  onClick={() => setDeleteTarget(file)}
                >
                  <Trash2 size={15} aria-hidden="true" />
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}

      {pages > 1 && (
        <nav className="pager" aria-label={t("File pages", "文件分页")}>
          <Button
            aria-label={t("Previous page", "上一页")}
            variant="outline"
            size="sm"
            disabled={page === 1}
            onClick={() => changePage(page - 1)}
          >
            <ChevronLeft size={16} aria-hidden="true" />
            {t("Previous", "上一页")}
          </Button>
          <span
            className="tabular text-sm text-[var(--muted)]"
            aria-live="polite"
          >
            {page} / {pages}
          </span>
          <Button
            aria-label={t("Next page", "下一页")}
            variant="outline"
            size="sm"
            disabled={page === pages}
            onClick={() => changePage(page + 1)}
          >
            {t("Next", "下一页")}
            <ChevronRight size={16} aria-hidden="true" />
          </Button>
        </nav>
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("Delete saved file?", "删除已保存文件？")}
        description={t(
          `Permanently remove “${deleteTarget?.path || ""}” from the server download directory.`,
          `将从服务器下载目录永久删除“${deleteTarget?.path || ""}”。`,
        )}
        confirmLabel={t("Delete", "删除")}
        busy={deleting}
        onConfirm={confirmDelete}
        onClose={() => setDeleteTarget(undefined)}
      />
    </>
  );
}
