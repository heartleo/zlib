import { useBookSelection } from "../lib/useBookSelection";
import { useState } from "react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { CountingNumber } from "@animate-ui/react/primitives/texts/counting-number";
import { Download, Heart, RefreshCw } from "lucide-react";
import { api, msg, useT, type Book, type Feed, type Settings } from "../api";
import { BookCover } from "../components/BookCover";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { Button } from "../components/ui/button";
import { Skeleton } from "../components/ui/skeleton";

function useCollection(feed: "history" | "favorites") {
  const path = "books/" + feed;
  // Share invalidation with the book feeds, but keep paginated data separate.
  const query = useInfiniteQuery({
    queryKey: [path, "dashboard"],
    initialPageParam: 1,
    queryFn: ({ pageParam }) => api<Feed>(path + "?page=" + pageParam),
    getNextPageParam: (last, pages) =>
      pages.length < last.total_pages ? pages.length + 1 : undefined,
  });
  const pages = query.data?.pages || [];
  const books = [
    ...new Map(pages.flatMap((p) => p.books).map((b) => [b.id, b])).values(),
  ];
  const partial = pages.some((p) => p.partial);
  return {
    query,
    books,
    partial,
    complete: query.isSuccess && !partial && !query.hasNextPage,
  };
}

function Formats({ books }: { books: Book[] }) {
  const t = useT();
  const counts = new Map<string, number>();
  for (const b of books) {
    const format = b.extension?.trim().toUpperCase() || t("Unknown", "未知");
    counts.set(format, (counts.get(format) || 0) + 1);
  }
  const rows = [...counts].sort((a, b) => b[1] - a[1]);
  if (rows.length > 5)
    rows.push([
      t("Other", "其他"),
      rows.splice(4).reduce((sum, [, count]) => sum + count, 0),
    ]);
  return (
    <ul
      className="format-stats"
      aria-label={t("Books by format", "按格式统计")}
    >
      {rows.map(([name, n]) => (
        <li key={name}>
          <span>{name}</span>
          <div className="stat-track" aria-hidden="true">
            <div style={{ width: (n / books.length) * 100 + "%" }} />
          </div>
          <span>{n}</span>
        </li>
      ))}
    </ul>
  );
}

function Summary({
  collection,
  downloads = false,
}: {
  collection: ReturnType<typeof useCollection>;
  downloads?: boolean;
}) {
  const t = useT();
  const { books, query, partial } = collection;
  const Icon = downloads ? Download : Heart;
  const pages = query.data?.pages;
  return (
    <section
      className="panel stat-summary"
      data-stat={downloads ? "downloads" : "favorites"}
    >
      <h2>
        <Icon size={18} aria-hidden="true" />
        {downloads ? t("Downloads", "下载") : t("Favorites", "收藏")}
      </h2>
      {query.isPending && <Skeleton className="h-28 w-full" />}
      {pages && (
        <>
          <div className="stat-covers" aria-hidden="true">
            {books
              .slice(0, 3)
              .reverse()
              .map((book) => (
                <BookCover key={book.id} book={book} showBadge={false} />
              ))}
          </div>
          <div className="stat-total">
            <CountingNumber
              number={books.length}
              transition={{ type: "tween", duration: 0.38, ease: "easeOut" }}
            />
            {t(books.length === 1 ? "book" : "books", "本")}
          </div>
          {books.length ? (
            <Formats books={books} />
          ) : (
            <p>
              {downloads
                ? t("No downloads recorded.", "暂无下载记录。")
                : t(
                    "Use the heart on a book to save it here.",
                    "点按图书上的爱心即可收藏。",
                  )}
            </p>
          )}
          {partial && (
            <p role="status">
              {t(
                "Z-Library is unavailable. Only local favorites are included.",
                "暂时无法连接 Z-Library，仅统计保存在此服务器上的收藏。",
              )}
            </p>
          )}
          {query.hasNextPage && (
            <p>
              {t(
                `Based on ${pages.length} of ${pages.at(-1)!.total_pages} pages`,
                `仅统计已载入的 ${pages.length} / ${pages.at(-1)!.total_pages} 页`,
              )}
            </p>
          )}
        </>
      )}
      {query.error && <p role="alert">{msg(query.error.message)}</p>}
      {(query.hasNextPage || query.error || partial) && (
        <Button
          variant="outline"
          disabled={query.isFetching}
          onClick={() =>
            query.hasNextPage && !query.isRefetchError && !partial
              ? query.fetchNextPage()
              : query.refetch()
          }
        >
          {query.error || partial
            ? t("Retry", "重试")
            : downloads
              ? t("Load more downloads", "加载更多下载记录")
              : t("Load more favorites", "加载更多收藏")}
        </Button>
      )}
    </section>
  );
}

export default function Dashboard({ s }: { s: Settings }) {
  const t = useT();
  const history = useCollection("history");
  const favorites = useCollection("favorites");
  const [selected, setSelected] = useBookSelection();
  const busy = history.query.isFetching || favorites.query.isFetching;
  const downloaded = new Set(history.books.map((b) => b.id));
  const pending = favorites.books.filter((b) => !downloaded.has(b.id));
  const total = favorites.books.length;
  const matched = total - pending.length;
  const [showDownloaded, setShowDownloaded] = useState(false);
  const downloadedOnly = !pending.length || (showDownloaded && matched > 0);
  const comparisonBooks = downloadedOnly
    ? favorites.books.filter((b) => downloaded.has(b.id))
    : pending;
  return (
    <>
      <div className="page-head">
        <h1>{t("Dashboard", "仪表盘")}</h1>
        <Button
          variant="outline"
          disabled={busy}
          onClick={() => {
            history.query.refetch();
            favorites.query.refetch();
          }}
        >
          <RefreshCw
            size={15}
            aria-hidden="true"
            className={busy ? "animate-spin" : ""}
          />
          {t("Refresh", "刷新")}
        </Button>
      </div>
      <div className="library-stats tabular">
        <Summary collection={history} downloads />
        <Summary collection={favorites} />
      </div>
      {history.complete && favorites.complete && total > 0 && (
        <section className="stat-shelf">
          <div className="section-head">
            <h2>
              {!pending.length
                ? t("All favorites appear in downloads", "全部收藏均有下载记录")
                : t("Favorites and downloads", "收藏与下载")}
            </h2>
            <span className="tabular">
              {t(
                `${matched} of ${total} downloaded`,
                `有下载记录 ${matched} / ${total} 本`,
              )}
            </span>
          </div>
          <div className="stat-track comparison-progress" aria-hidden="true">
            <div style={{ width: (matched / total) * 100 + "%" }} />
          </div>
          {pending.length > 0 && matched > 0 ? (
            <div
              className="comparison-filter"
              role="group"
              aria-label={t(
                "Filter favorites by download status",
                "按下载状态筛选收藏",
              )}
            >
              <button
                type="button"
                aria-pressed={!downloadedOnly}
                onClick={() => setShowDownloaded(false)}
              >
                {t("Not downloaded", "无下载记录")}{" "}
                <span aria-hidden="true">{pending.length}</span>
              </button>
              <button
                type="button"
                aria-pressed={downloadedOnly}
                onClick={() => setShowDownloaded(true)}
              >
                {t("Downloaded", "有下载记录")}{" "}
                <span aria-hidden="true">{matched}</span>
              </button>
            </div>
          ) : (
            !matched && (
              <p className="comparison-explainer">
                {t(
                  "None of your favorites appear in your current download history.",
                  "当前下载历史中暂时没有这些收藏。",
                )}
              </p>
            )
          )}
          {comparisonBooks.length > 0 && (
            <div className="books">
              {comparisonBooks.map((book) => (
                <BookCard
                  key={book.id}
                  book={book}
                  view="grid"
                  onOpen={setSelected}
                />
              ))}
            </div>
          )}
        </section>
      )}
      {selected && (
        <BookDetailModal
          s={s}
          book={selected}
          saved
          close={() => setSelected(undefined)}
        />
      )}
    </>
  );
}
