import { Heart, Trash2, Download } from "lucide-react";
import type { Book } from "../api";
import { useT } from "../api";
import { formatBadgeClass } from "../lib/catalog";
import { BookCover } from "./BookCover";
import { Button } from "./ui/button";

export function BookCard({
  book,
  view,
  favorited,
  onOpen,
  onToggleFavorite,
  onDeleteHistory,
}: {
  book: Book;
  view: string;
  favorited: boolean;
  onOpen: (b: Book) => void;
  onToggleFavorite?: (b: Book, add: boolean) => void;
  onDeleteHistory?: (b: Book) => void;
}) {
  const t = useT();
  const ext = book.extension?.trim().toUpperCase();
  const metaParts = [ext, book.year, book.size].filter(Boolean);

  if (view === "list") {
    return (
      <article className="book-card">
        <button
          type="button"
          className="book-open-btn"
          onClick={() => onOpen(book)}
        >
          <BookCover book={book} showBadge={false} />
          <div className="caption">
            <strong>{book.name}</strong>
            <span>{book.authors?.join(", ") || t("Unknown author", "未知作者")}</span>
            <div className="list-row-meta">
              {ext && (
                <span
                  translate="no"
                  className={`fmt-pill ${formatBadgeClass(ext)}`}
                >
                  {ext}
                </span>
              )}
              {book.year && (
                <small className="tabular">{book.year}</small>
              )}
              {book.size && (
                <small className="tabular">{book.size}</small>
              )}
              {book.language && <small>{book.language}</small>}
              {book.date && (
                <small className="tabular">{book.date}</small>
              )}
            </div>
          </div>
        </button>
        <div className="list-row-actions">
          {onToggleFavorite && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={
                favorited
                  ? t("Remove favorite", "取消收藏")
                  : t("Add favorite", "添加收藏")
              }
              aria-pressed={favorited}
              onClick={() => onToggleFavorite(book, !favorited)}
            >
              <Heart
                size={16}
                aria-hidden="true"
                className={favorited ? "text-rose-500" : undefined}
                fill={favorited ? "currentColor" : "none"}
              />
            </Button>
          )}
          {onDeleteHistory && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={t("Delete history entry", "删除下载记录")}
              onClick={() => onDeleteHistory(book)}
            >
              <Trash2 size={16} aria-hidden="true" />
            </Button>
          )}
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onOpen(book)}
          >
            <Download size={14} aria-hidden="true" />
            {t("Details", "详情")}
          </Button>
        </div>
      </article>
    );
  }

  return (
    <article className="book-card">
      {onDeleteHistory && (
        <button
          type="button"
          className="book-del-btn"
          aria-label={t("Delete history entry", "删除下载记录")}
          onClick={() => onDeleteHistory(book)}
        >
          <Trash2 size={14} aria-hidden="true" />
        </button>
      )}
      {onToggleFavorite && (
        <button
          type="button"
          className="book-fav-btn"
          aria-label={
            favorited
              ? t("Remove favorite", "取消收藏")
              : t("Add favorite", "添加收藏")
          }
          aria-pressed={favorited}
          onClick={() => onToggleFavorite(book, !favorited)}
        >
          <Heart
            size={15}
            aria-hidden="true"
            fill={favorited ? "currentColor" : "none"}
          />
        </button>
      )}
      <button
        type="button"
        className="book-open-btn"
        onClick={() => onOpen(book)}
      >
        <BookCover book={book} />
        <div className="caption">
          <strong title={book.name}>{book.name}</strong>
          <span>{book.authors?.join(", ") || "\u00a0"}</span>
          <small className="tabular">
            {metaParts.length > 0 ? metaParts.join(" · ") : "\u00a0"}
          </small>
          {book.date && (
            <small className="tabular text-[var(--accent-text)]">
              {book.date}
            </small>
          )}
        </div>
      </button>
    </article>
  );
}
