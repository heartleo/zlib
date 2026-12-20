import { useId } from "react";
import { FavoriteButton } from "./FavoriteButton";
import { Trash2 } from "lucide-react";
import type { Book } from "../api";
import { useT } from "../api";
import { formatBadgeClass } from "../lib/catalog";
import { BookCover } from "./BookCover";
import { Button } from "./ui/button";

export function displayBook(book: Book, untitled: string) {
  const authors = book.authors?.map((a) => a?.trim()).filter(Boolean);
  const year = book.year?.trim();
  return {
    ...book,
    name: book.name?.trim() || untitled,
    authors: [...new Set(authors)],
    year: year === "0" ? undefined : year,
  };
}

export function BookCard({
  book,
  view,
  favorited,
  onOpen,
  onDeleteHistory,
}: {
  book: Book;
  view: string;
  favorited?: boolean;
  onOpen: (b: Book) => void;
  onDeleteHistory?: (b: Book) => void;
}) {
  const t = useT();
  const titleId = useId();
  const display = displayBook(book, t("Untitled", "无标题"));
  const authors = display.authors.join(", ") || t("Unknown author", "未知作者");
  const ext = book.extension?.trim().toUpperCase();
  const meta = [ext, display.year, book.size].filter(Boolean).join(" · ");
  const list = view === "list";
  const deleteLabel = t("Delete history entry", "删除下载记录");

  const actions = (
    <>
      {favorited !== undefined && (
        <FavoriteButton
          id={book.id}
          saved={favorited}
          titleId={titleId}
          placement={list ? "list" : "grid"}
        />
      )}
      {onDeleteHistory && (
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className={list ? undefined : "book-del-btn"}
          title={deleteLabel}
          aria-label={deleteLabel}
          aria-describedby={titleId}
          aria-haspopup="dialog"
          onClick={() => onDeleteHistory(display)}
        >
          <Trash2 size={16} aria-hidden="true" />
        </Button>
      )}
    </>
  );

  return (
    <article className="book-card" aria-labelledby={titleId}>
      <button
        type="button"
        className="book-open-btn"
        aria-haspopup="dialog"
        onClick={() => onOpen(book)}
      >
        <BookCover book={display} showBadge={false} />
        <div className="caption">
          <strong id={titleId} title={display.name}>
            {display.name}
          </strong>
          <span title={authors}>{authors}</span>
          {list ? (
            (meta || book.language || book.date) && (
              <div className="list-row-meta">
                {ext && (
                  <span
                    translate="no"
                    className={`fmt-pill ${formatBadgeClass(ext)}`}
                  >
                    {ext}
                  </span>
                )}
                {display.year && (
                  <small className="tabular">{display.year}</small>
                )}
                {book.size && <small className="tabular">{book.size}</small>}
                {book.language && <small>{book.language}</small>}
                {book.date && <small className="tabular">{book.date}</small>}
              </div>
            )
          ) : (
            <>
              {meta && <small className="tabular">{meta}</small>}
              {book.date && (
                <small className="tabular text-[var(--accent-text)]">
                  {book.date}
                </small>
              )}
            </>
          )}
        </div>
      </button>
      {list && (favorited !== undefined || onDeleteHistory) ? (
        <div className="list-row-actions">{actions}</div>
      ) : (
        actions
      )}
    </article>
  );
}
