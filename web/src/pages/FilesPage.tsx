import { useMemo, useState } from "react";
import {
  Download,
  FolderOpen,
  LoaderCircle,
  Search,
  Send,
  Smartphone,
  Trash2,
  X,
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
  type ServerFile,
  type ServerFilesResponse,
} from "../api";
import {
  formatBadgeClass,
  formatBytes,
  formatDate,
} from "../lib/catalog";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { Button } from "../components/ui/button";

export function FilesPage() {
  const t = useT();
  const zh = language(ui((st) => st.locale));
  const query = useAPI<ServerFilesResponse>("files");
  const files = query.data?.files || [];

  const [needle, setNeedle] = useState("");
  const [format, setFormat] = useState("");
  const [busyKey, setBusyKey] = useState("");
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

  async function deliver(file: ServerFile, target: "kindle" | "weread") {
    const key = file.path + ":" + target;
    setBusyKey(key);
    try {
      await api("files/deliver", { path: file.path, target });
      toast(
        target === "kindle"
          ? t("Sent to Kindle", "已发送到 Kindle")
          : t("Imported to WeRead", "已导入微信读书"),
      );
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
          <div className="page-icon">
            <FolderOpen size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>{t("Server library", "服务器书库")}</h1>
            <div className="page-sub">
              {query.data?.root
                ? `${query.data.root} · `
                : ""}
              <span className="tabular">
                {t(`${files.length} files`, `${files.length} 个文件`)}
              </span>
            </div>
          </div>
        </div>
      </div>

      {files.length > 0 && (
        <div className="filter-toolbar">
          <div className="filter-toolbar-row">
            <div className="filter-search-box">
              <Search size={15} aria-hidden="true" />
              <input
                type="text"
                value={needle}
                onChange={(e) => setNeedle(e.target.value)}
                placeholder={t("Filter saved files…", "筛选已保存文件…")}
                aria-label={t("Filter saved files", "筛选已保存文件")}
              />
              {needle && (
                <button
                  type="button"
                  className="clear-input-btn"
                  aria-label={t("Clear filter", "清空筛选")}
                  onClick={() => setNeedle("")}
                >
                  <X size={14} aria-hidden="true" />
                </button>
              )}
            </div>

            <div className="format-pills-scroll">
              <button
                type="button"
                className="fmt-filter-pill"
                aria-pressed={format === ""}
                onClick={() => setFormat("")}
              >
                <span>{t("All", "全部")}</span>
                <span className="count">{files.length}</span>
              </button>
              {formatCounts.map(([ext, cnt]) => (
                <button
                  key={ext}
                  type="button"
                  className="fmt-filter-pill"
                  aria-pressed={format === ext}
                  onClick={() => setFormat(format === ext ? "" : ext)}
                >
                  <span
                    translate="no"
                    className={`fmt-pill ${formatBadgeClass(ext)}`}
                  >
                    {ext}
                  </span>
                  <span className="count">{cnt}</span>
                </button>
              ))}
            </div>
          </div>
        </div>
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
          <FolderOpen aria-hidden="true" />
          <p>
            {files.length === 0
              ? t(
                  "No books saved on this server yet. Open any book and choose “Save copy”.",
                  "服务器暂无已保存图书。打开任意图书并点击“存到服务器”即可保存。",
                )
              : t("No matching files", "未找到匹配的文件")}
          </p>
        </div>
      ) : (
        <div className="files-list">
          {filtered.map((file) => (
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
                    {t("Download", "下载")}
                  </a>
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={!!busyKey}
                  onClick={() => deliver(file, "kindle")}
                >
                  {busyKey === file.path + ":kindle" ? (
                    <LoaderCircle
                      size={14}
                      className="animate-spin"
                      aria-hidden="true"
                    />
                  ) : (
                    <Send size={14} aria-hidden="true" />
                  )}
                  Kindle
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={!!busyKey}
                  onClick={() => deliver(file, "weread")}
                >
                  {busyKey === file.path + ":weread" ? (
                    <LoaderCircle
                      size={14}
                      className="animate-spin"
                      aria-hidden="true"
                    />
                  ) : (
                    <Smartphone size={14} aria-hidden="true" />
                  )}
                  {t("WeRead", "微信读书")}
                </Button>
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
