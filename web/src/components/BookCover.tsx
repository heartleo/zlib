import { useState } from "react";
import { BookOpen } from "lucide-react";
import type { Book } from "../api";
import { formatBadgeClass } from "../lib/catalog";

export function BookCover({
  book,
  showBadge = true,
}: {
  book: Book;
  showBadge?: boolean;
}) {
  const [bad, setBad] = useState(false);
  const ext = book.extension?.trim().toUpperCase();
  return (
    <div className="cover" data-tint={book.name.length % 5}>
      {book.cover && !bad ? (
        <img
          src={book.cover}
          alt=""
          width={200}
          height={300}
          loading="lazy"
          decoding="async"
          onError={() => setBad(true)}
        />
      ) : (
        <>
          <BookOpen size={22} className="cover-fallback-icon" aria-hidden="true" />
          <strong>{book.name}</strong>
          <small>{book.authors?.[0]}</small>
        </>
      )}
      {showBadge && ext && (
        <span
          translate="no"
          className={`fmt-pill cover-badge ${formatBadgeClass(ext)}`}
        >
          {ext}
        </span>
      )}
    </div>
  );
}
