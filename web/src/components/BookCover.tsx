import { useState } from "react";
import { Skeleton } from "./ui/skeleton";
import type { Book } from "../api";
import { formatBadgeClass } from "../lib/catalog";

// Locally drawn jackets keep books distinguishable when a cover is unavailable.
const motifs = [
  <>
    <circle cx="67" cy="18" r="14" />
    <path d="M0 44 33 17 61 42 79 33 100 47v14H0Z" opacity=".5" />
    <path d="M0 42q35-16 100 7v16H0Z" />
  </>,
  <>
    {Array.from({ length: 12 }, (_, i) => (
      <ellipse
        key={i}
        cx="50"
        cy="32"
        rx="12"
        ry="31"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.5"
        transform={`rotate(${i * 15} 50 32)`}
      />
    ))}
  </>,
  <>
    <circle cx="34" cy="31" r="28" />
    <circle
      cx="65"
      cy="31"
      r="28"
      fill="#ef954d"
      style={{ mixBlendMode: "multiply" }}
    />
  </>,
  <>
    {Array.from({ length: 9 }, (_, i) => (
      <path
        key={i}
        d="M-5 9Q24-6 50 8T105 9"
        stroke="currentColor"
        fill="none"
        strokeWidth="2"
        transform={`translate(0 ${i * 6})`}
      />
    ))}
  </>,
  <>
    {Array.from({ length: 5 }, (_, i) => (
      <rect
        key={i}
        x={12 + i * 15}
        y={28 - i * 7}
        width="12"
        height="50"
        opacity={0.44 + i * 0.14}
      />
    ))}
  </>,
  <>
    <path d="M18 62V33a32 32 0 0 1 64 0v29Z" />
    <circle cx="50" cy="32" r="19" fill="#f9d08a" />
  </>,
];
export function BookCover({
  book,
  showBadge = true,
}: {
  book: Book;
  showBadge?: boolean;
}) {
  const ext = book.extension?.trim().toUpperCase();
  const tint = (parseInt(book.id, 10) || book.name.length) % motifs.length;
  return (
    <div className="cover" data-tint={tint} aria-hidden="true">
      <Jacket key={book.cover} book={book} tint={tint} />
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

// A cover can arrive much later than its title. Keep the same 2:3 frame
// through loading, decode, and the local fallback for a broken image.
function Jacket({ book, tint }: { book: Book; tint: number }) {
  const [state, setState] = useState<"loading" | "ready" | "error">("loading");
  if (!book.cover || state === "error") {
    return (
      <>
        <strong>{book.name}</strong>
        <small>{book.authors?.[0]}</small>
        <svg viewBox="0 0 100 64" fill="currentColor">
          {motifs[tint]}
        </svg>
      </>
    );
  }
  return (
    <>
      {state === "loading" && <Skeleton className="cover-placeholder" />}
      <img
        src={book.cover}
        alt=""
        width={200}
        height={300}
        loading="lazy"
        decoding="async"
        data-ready={state === "ready"}
        onLoad={() => setState("ready")}
        onError={() => setState("error")}
      />
    </>
  );
}
