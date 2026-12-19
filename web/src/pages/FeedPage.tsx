import { useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import {
  Activity,
  BookOpen,
  ChevronLeft,
  ChevronRight,
  Flame,
  Heart,
  History,
  LayoutGrid,
  List,
  Search,
  Sparkles,
  X,
} from "lucide-react";
import {
  api,
  client,
  handle,
  isBookFavorited,
  msg,
  toast,
  ui,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Feed,
  type Settings,
} from "../api";
import { formatBadgeClass } from "../lib/catalog";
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

  const [selected, setSelected] = useState<Book>();
  const [localFilter, setLocalFilter] = useState("");
  const [formatFilter, setFormatFilter] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<Book>();
  const [deleting, setDeleting] = useState(false);

  const paged = feed === "favorites" || feed === "history";
  const query = useAPI<Feed>(
    "books/" + feed + "?page=" + (paged ? page : 1),
  );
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

  async function toggleFav(book: Book, add: boolean) {
    try {
      await api("favorite/" + encodeURIComponent(book.id), { add });
      toast(
        add
          ? t("Saved to favorites on this server", "已收藏到此服务器")
          : t("Removed from favorites", "已取消收藏"),
      );
      await Promise.all([
        client.invalidateQueries({ queryKey: ["favorites/ids"] }),
        client.invalidateQueries({
          predicate: (q) => String(q.queryKey[0]).startsWith("books/favorites"),
        }),
      ]);
    } catch (e) {
      handle(e);
    }
  }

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

  const meta = {
    popular: {
      icon: Flame,
      title: t("Popular", "热门图书"),
      subtitle: t("Trending across Z-Library", "Z-Library 热门榜单"),
    },
    recommended: {
      icon: Sparkles,
      title: t("For you", "为你推荐"),
      subtitle: t("Personalized recommendations", "个性化猜你喜欢"),
    },
    favorites: {
      icon: Heart,
      title: t("Favorites", "收藏"),
      subtitle: t(
        "Includes Z-Library favorites. Changes are saved only on this server.",
        "包含 Z-Library 的收藏。添加和移除仅在此服务器生效。",
      ),
    },
    history: {
      icon: History,
      title: t("Downloads", "下载历史"),
      subtitle: t("Your Z-Library download history", "Z-Library 下载记录"),
    },
  }[feed];
  const Icon = meta.icon;

  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <div className="page-icon">
            <Icon size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>{meta.title}</h1>
            <div className="page-sub">
              {meta.subtitle}
              {books.length > 0 && (
                <span className="tabular">
                  {" · "}
                  {t(`${books.length} books`, `${books.length} 本图书`)}
                </span>
              )}
            </div>
          </div>
        </div>

        <div className="switch">
          {(["grid", "list"] as const).map((id, i) => (
            <Button
              key={id}
              aria-label={id}
              size="sm"
              variant="ghost"
              aria-pressed={view === id}
              onClick={() => ui.setState({ view: id })}
            >
              {i ? (
                <List size={16} aria-hidden="true" />
              ) : (
                <LayoutGrid size={16} aria-hidden="true" />
              )}
            </Button>
          ))}
        </div>
      </div>

      {books.length > 0 && (
        <div className="filter-toolbar">
          <div className="filter-toolbar-row">
            <div className="filter-search-box">
              <Search size={15} aria-hidden="true" />
              <input
                type="text"
                value={localFilter}
                onChange={(e) => setLocalFilter(e.target.value)}
                placeholder={t(
                  "Filter loaded books by title or author…",
                  "在当前列表中按书名或作者筛选…",
                )}
                aria-label={t("Filter current list", "筛选当前列表")}
              />
              {localFilter && (
                <button
                  type="button"
                  className="clear-input-btn"
                  aria-label={t("Clear filter", "清空筛选")}
                  onClick={() => setLocalFilter("")}
                >
                  <X size={14} aria-hidden="true" />
                </button>
              )}
            </div>

            <div className="format-pills-scroll">
              <button
                type="button"
                className="fmt-filter-pill"
                aria-pressed={formatFilter === ""}
                onClick={() => setFormatFilter("")}
              >
                <span>{t("All", "全部")}</span>
                <span className="count">{books.length}</span>
              </button>
              {formatCounts.map(([ext, cnt]) => (
                <button
                  key={ext}
                  type="button"
                  className="fmt-filter-pill"
                  aria-pressed={formatFilter === ext}
                  onClick={() =>
                    setFormatFilter(formatFilter === ext ? "" : ext)
                  }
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
        <div className="books">
          {Array.from({ length: 12 }, (_, i) => (
            <div className="cover animate-pulse" key={i} />
          ))}
        </div>
      ) : query.error ? (
        <div className="empty">
          <p>{msg(query.error.message)}</p>
          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => query.refetch()}>
              {t("Retry", "重试")}
            </Button>
            <Button asChild variant="subtle">
              <Link to="/doctor">
                <Activity size={14} aria-hidden="true" />
                {t("Check mirrors", "检测镜像")}
              </Link>
            </Button>
          </div>
        </div>
      ) : !filtered.length ? (
        <div className="empty">
          <BookOpen aria-hidden="true" />
          <p>{t("No books found", "暂无图书")}</p>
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
              onToggleFavorite={toggleFav}
              onDeleteHistory={
                feed === "history" ? setDeleteTarget : undefined
              }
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
            {t("Prev", "上一页")}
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
          onDeleteHistory={
            feed === "history" ? setDeleteTarget : undefined
          }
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
