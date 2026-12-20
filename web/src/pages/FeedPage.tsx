import { CollectionError } from "../components/CollectionError";
import { useBookSelection } from "../lib/useBookSelection";
import { Illustration } from "@/components/Illustration";
import { BooksSkeleton } from "../components/BooksSkeleton";
import { ViewSwitch } from "../components/ViewSwitch";
import { useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { HardDrive, ChevronLeft, ChevronRight } from "lucide-react";
import {
  api,
  client,
  handle,
  isBookFavorited,
  toast,
  ui,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Feed,
  type Settings,
} from "../api";
import { CollectionFilter } from "../components/CollectionFilter";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { Button } from "../components/ui/button";

export function FeedPage({
  feed,
  s,
}: {
  feed: "popular" | "recommended" | "favorites" | "history";
  s: Settings;
}) {
  const t = useT();
  const view = ui((st) => st.view);
  const [sp, setSp] = useSearchParams();
  const page = Math.max(1, Number(sp.get("page") || "1") || 1);

  const [selected, setSelected] = useBookSelection();
  const [localFilter, setLocalFilter] = useState("");
  const [formatFilter, setFormatFilter] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<Book>();
  const [deleting, setDeleting] = useState(false);

  const paged = feed === "favorites" || feed === "history";
  const query = useAPI<Feed>("books/" + feed + "?page=" + (paged ? page : 1));
  const favIDs = useFavoriteIDs(s.signedIn);
  const books = query.data?.books || [];

  const formatCounts = useMemo(() => {
    const counts = new Map<string, number>();
    for (const b of books) {
      const ext = (b.extension || "").trim().toUpperCase();
      if (!ext) continue;
      counts.set(ext, (counts.get(ext) || 0) + 1);
    }
    return [...counts.entries()].sort((a, b) => b[1] - a[1]);
  }, [books]);

  const filtered = useMemo(() => {
    const needle = localFilter.trim().toLowerCase();
    return books.filter((b) => {
      if (
        formatFilter &&
        (b.extension || "").trim().toUpperCase() !== formatFilter
      ) {
        return false;
      }
      if (!needle) return true;
      return (
        b.name.toLowerCase().includes(needle) ||
        (b.authors || []).some((a) => a.toLowerCase().includes(needle))
      );
    });
  }, [books, formatFilter, localFilter]);

  async function confirmDeleteHistory() {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await api(
        "history/" + encodeURIComponent(deleteTarget.id),
        undefined,
        "DELETE",
      );
      toast(t("History entry deleted", "已删除下载记录"));
      if (selected?.id === deleteTarget.id) setSelected(undefined);
      setDeleteTarget(undefined);
      await client.invalidateQueries({
        predicate: (q) => String(q.queryKey[0]).startsWith("books/history"),
      });
    } catch (e) {
      handle(e);
    } finally {
      setDeleting(false);
    }
  }

  const multiPage = paged && (query.data?.total_pages || 0) > 1;
  const title = {
    popular: t("Popular", "热门图书"),
    recommended: t("For you", "为你推荐"),
    favorites: t("Favorites", "收藏"),
    history: t("Downloads", "下载历史"),
  }[feed];

  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <h1>{title}</h1>
          {query.data && (
            <span role="status" className="collection-count tabular">
              {formatFilter || localFilter
                ? t(
                    `${filtered.length} of ${books.length}`,
                    `${filtered.length} / ${books.length} 本`,
                  )
                : t(
                    `${books.length} ${books.length === 1 ? "book" : "books"}${multiPage ? " on this page" : ""}`,
                    `${multiPage ? "本页 " : ""}${books.length} 本`,
                  )}
            </span>
          )}
        </div>
        <ViewSwitch />
      </div>
      {feed === "favorites" && (
        <div className="collection-note">
          <span>
            {query.data?.partial
              ? t(
                  "Z-Library is unavailable. Showing favorites saved on this server.",
                  "暂时无法连接 Z-Library，仅显示保存在此服务器上的收藏。",
                )
              : t(
                  "Includes Z-Library favorites. Changes are saved only on this server.",
                  "包含 Z-Library 的收藏。添加和移除仅在此服务器生效。",
                )}
          </span>
          {query.data?.partial && (
            <Button
              variant="outline"
              size="sm"
              disabled={query.isFetching}
              onClick={() => query.refetch()}
            >
              {t("Retry", "重试")}
            </Button>
          )}
        </div>
      )}
      {feed === "history" && (
        <div className="collection-note">
          <span>
            {t(
              "This is your Z-Library download history. Server copies are stored separately.",
              "这里显示 Z-Library 账号的下载记录。服务器副本单独保存。",
            )}
          </span>
          <Link className="more" to="/files">
            <HardDrive size={15} aria-hidden="true" />
            {t("Saved copies", "已保存副本")}
          </Link>
        </div>
      )}

      {(query.isLoading || books.length > 0) && (
        <CollectionFilter
          label={t("Filter current list", "筛选当前列表")}
          placeholder={
            multiPage
              ? t(
                  "Filter this page by title or author…",
                  "按书名或作者筛选本页…",
                )
              : t("Title or author…", "书名或作者…")
          }
          query={localFilter}
          setQuery={setLocalFilter}
          format={formatFilter}
          setFormat={setFormatFilter}
          counts={formatCounts}
          total={books.length}
          loading={query.isLoading}
        />
      )}

      {query.isLoading ? (
        <BooksSkeleton view={view} />
      ) : query.error ? (
        <CollectionError error={query.error} retry={() => query.refetch()} />
      ) : !filtered.length ? (
        <div className="empty">
          <Illustration name="books" />
          <p>
            {localFilter || formatFilter
              ? multiPage
                ? t("No matches on this page.", "本页没有符合条件的图书。")
                : t(
                    "No books match these filters.",
                    "没有符合当前筛选条件的图书。",
                  )
              : feed === "favorites"
                ? t(
                    "Use the heart on a book to save it here.",
                    "点击图书上的爱心，即可在这里找到它。",
                  )
                : feed === "history"
                  ? t(
                      "Books you download will appear here.",
                      "下载过的图书会出现在这里。",
                    )
                  : t("No books found", "暂无图书")}
          </p>
          {(localFilter || formatFilter) && (
            <Button
              variant="outline"
              onClick={() => {
                setLocalFilter("");
                setFormatFilter("");
              }}
            >
              {t("Clear local filter", "清除筛选")}
            </Button>
          )}
        </div>
      ) : (
        <div className={"books " + view}>
          {filtered.map((b, i) => (
            <BookCard
              key={b.id + i}
              book={b}
              view={view}
              favorited={isBookFavorited(
                b.id,
                favIDs.data,
                feed === "favorites",
              )}
              onOpen={setSelected}
              onDeleteHistory={feed === "history" ? setDeleteTarget : undefined}
            />
          ))}
        </div>
      )}

      {paged && (page > 1 || (query.data?.total_pages || 0) > 1) && (
        <div className="pager">
          <Button
            aria-label={t("Previous page", "上一页")}
            variant="outline"
            size="sm"
            disabled={page <= 1}
            onClick={() => setSp({ page: String(page - 1) })}
          >
            <ChevronLeft size={16} aria-hidden="true" />
            {t("Previous", "上一页")}
          </Button>
          <span className="tabular text-sm text-[var(--muted)]">
            {page} / {query.data?.total_pages || page}
          </span>
          <Button
            aria-label={t("Next page", "下一页")}
            variant="outline"
            size="sm"
            disabled={page >= (query.data?.total_pages || 1)}
            onClick={() => setSp({ page: String(page + 1) })}
          >
            {t("Next", "下一页")}
            <ChevronRight size={16} aria-hidden="true" />
          </Button>
        </div>
      )}

      {selected && (
        <BookDetailModal
          book={selected}
          s={s}
          saved={feed === "favorites"}
          close={() => setSelected(undefined)}
          onDeleteHistory={feed === "history" ? setDeleteTarget : undefined}
        />
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("Delete history entry?", "删除这条下载记录？")}
        description={t(
          `Remove “${deleteTarget?.name || ""}” from Z-Library download history. Local files stay untouched.`,
          `将“${deleteTarget?.name || ""}”从 Z-Library 下载记录中移除。本地已保存文件不会被删除。`,
        )}
        confirmLabel={t("Delete", "删除")}
        busy={deleting}
        onConfirm={confirmDeleteHistory}
        onClose={() => setDeleteTarget(undefined)}
      />
    </>
  );
}
