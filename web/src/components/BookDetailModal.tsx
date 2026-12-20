import { useIsMutating } from "@tanstack/react-query";
import { useId, useState } from "react";
import { Link } from "react-router-dom";
import * as Dialog from "@radix-ui/react-dialog";
import {
  BookOpen,
  ChevronDown,
  ChevronUp,
  Copy,
  LoaderCircle,
  ShieldCheck,
  Star,
  Trash2,
  X,
} from "lucide-react";
import {
  handle,
  isBookFavorited,
  msg,
  toast,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Settings,
} from "../api";
import { formatBadgeClass, formatSynopsis } from "../lib/catalog";
import { BookActions } from "./BookActions";
import { FavoriteButton } from "./FavoriteButton";
import { displayBook } from "./BookCard";
import { BookCover } from "./BookCover";
import { useDialogFocus } from "./ConfirmDialog";
import { Button } from "./ui/button";

function cleanScore(raw?: string): string {
  const s = (raw || "").trim();
  if (!s || s === "0" || s === "0.0") return "";
  return s;
}

export function BookDetailModal({
  book,
  s,
  saved,
  close,
  onDeleteHistory,
}: {
  book: Book;
  s: Settings;
  saved: boolean;
  close: () => void;
  onDeleteHistory?: (b: Book) => void;
}) {
  const t = useT();
  const { initialFocus, ...focusHandlers } = useDialogFocus(close);
  const synopsisId = useId();

  const busy = useIsMutating({ mutationKey: ["book-transfer", book.id] });
  const id = encodeURIComponent(book.id);
  const detail = useAPI<Book>("book/" + id);
  const favIDs = useFavoriteIDs(s.signedIn);
  const b = displayBook(
    {
      ...book,
      ...detail.data,
      id: book.id,
      authors: detail.data?.authors?.some((author) => author?.trim())
        ? detail.data.authors
        : book.authors,
      cover: detail.data?.cover || book.cover,
      date: detail.data?.date || book.date,
    },
    book.name?.trim() || t("Untitled", "无标题"),
  );

  const liked = isBookFavorited(b.id, favIDs.data, saved);
  const [expanded, setExpanded] = useState(false);

  function copyID() {
    Promise.resolve()
      .then(() => navigator.clipboard.writeText(b.id))
      .then(() => toast(t("Book ID copied", "已复制图书 ID")))
      .catch(handle);
  }

  const ext = b.extension?.trim().toUpperCase();
  const rating = cleanScore(b.rating);
  const quality = cleanScore(b.quality);
  const qualityLabel = quality
    ? /^\d+(?:\.\d+)?$/.test(quality)
      ? t(`Quality ${quality}`, `质量 ${quality}`)
      : quality
    : "";
  const categories = [
    ...new Set(
      (b.categories || "")
        .split(/[;,]/)
        .map((x) => x.trim())
        .filter(Boolean),
    ),
  ];

  const paragraphs = formatSynopsis(b.description);
  const totalChars = paragraphs.reduce((sum, p) => sum + p.length, 0);
  const canCollapse = paragraphs.length > 4 || totalChars > 420;
  const visibleParagraphs =
    canCollapse && !expanded
      ? (() => {
          const out: string[] = [];
          let used = 0;
          for (const p of paragraphs) {
            if (out.length >= 3 || used >= 360) break;
            if (used + p.length > 380 && out.length > 0) break;
            const slice = p.length > 380 ? p.slice(0, 380).trimEnd() + "…" : p;
            out.push(slice);
            used += slice.length;
          }
          return out.length ? out : [paragraphs[0]];
        })()
      : paragraphs;

  const facts = [
    [t("Publisher", "出版社"), b.publisher],
    [t("Edition", "版本"), b.edition],
    ["ISBN", b.isbn_13 || b.isbn || b.isbn_10],
    [t("Downloaded", "下载日期"), b.date],
    [t("Categories", "分类"), categories.join(" · ")],
  ].filter(([, value]) => value);
  const summary = [
    b.year,
    b.language,
    b.pages && t(`${b.pages} pages`, `${b.pages} 页`),
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <Dialog.Root open onOpenChange={(v) => !v && close()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content
          className="modal-center detail-modal"
          {...focusHandlers}
        >
          <div className="detail-topbar">
            <div className="flex shrink-0 items-center gap-2">
              <BookOpen size={16} aria-hidden="true" />
              {t("Book details", "图书详情")}
            </div>
            <button
              type="button"
              className="detail-copy"
              onClick={copyID}
              aria-label={t(`Copy book ID ${b.id}`, `复制图书 ID ${b.id}`)}
            >
              <Copy size={14} aria-hidden="true" />
              <span translate="no" className="truncate">
                {b.id}
              </span>
            </button>
            <FavoriteButton id={b.id} placement="detail" saved={liked} />
            <Dialog.Close
              ref={initialFocus}
              className="detail-close-btn"
              aria-label={t("Close", "关闭")}
            >
              <X size={18} aria-hidden="true" />
            </Dialog.Close>
          </div>
          <div className="detail-body">
            <div className="detail-grid">
              <BookCover book={b} showBadge={false} />
              <div className="detail-heading">
                <Dialog.Title className="detail-title">{b.name}</Dialog.Title>
                <Dialog.Description className="detail-authors">
                  {b.authors.length
                    ? b.authors.map((author) => (
                        <Link
                          key={author}
                          to={"/search?q=" + encodeURIComponent(author)}
                          onClick={close}
                          title={t(
                            "Find books by this author",
                            "搜索这位作者的图书",
                          )}
                        >
                          {author}
                        </Link>
                      ))
                    : t("Unknown author", "未知作者")}
                </Dialog.Description>
                {summary && <p className="detail-summary">{summary}</p>}
                {(ext || b.size || rating || qualityLabel) && (
                  <div className="detail-scores tabular">
                    {ext && (
                      <span
                        translate="no"
                        className={`fmt-pill ${formatBadgeClass(ext)}`}
                      >
                        {ext}
                      </span>
                    )}
                    {b.size && <span>{b.size}</span>}
                    {rating && (
                      <span title={t("Reader rating", "读者评分")}>
                        <Star
                          size={14}
                          fill="currentColor"
                          aria-hidden="true"
                        />
                        <span className="sr-only">{t("Rating", "评分")} </span>
                        {rating}
                      </span>
                    )}
                    {qualityLabel && (
                      <span>
                        <ShieldCheck size={15} aria-hidden="true" />
                        {qualityLabel}
                      </span>
                    )}
                  </div>
                )}
              </div>
              <BookActions book={b} s={s} />
            </div>
            {detail.isLoading && !b.description && (
              <div
                className="detail-section flex items-center gap-2"
                role="status"
              >
                <LoaderCircle
                  size={16}
                  className="animate-spin"
                  aria-hidden="true"
                />
                {t("Loading book details…", "正在加载图书详情…")}
              </div>
            )}
            {detail.error && (
              <div className="detail-section flex flex-wrap items-center gap-2">
                <p role="alert">{msg(detail.error.message)}</p>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => detail.refetch()}
                >
                  {t("Retry", "重试")}
                </Button>
              </div>
            )}
            {visibleParagraphs.length > 0 && (
              <section className="detail-section">
                <div className="detail-section-head">
                  <h3>{t("Synopsis", "图书简介")}</h3>
                  {canCollapse && (
                    <button
                      type="button"
                      aria-controls={synopsisId}
                      aria-expanded={expanded}
                      className="more"
                      onClick={() => setExpanded((v) => !v)}
                    >
                      {expanded
                        ? t("Show less", "收起")
                        : t("Show more", "展开全部")}
                      {expanded ? (
                        <ChevronUp size={15} aria-hidden="true" />
                      ) : (
                        <ChevronDown size={15} aria-hidden="true" />
                      )}
                    </button>
                  )}
                </div>
                <div id={synopsisId} className="detail-synopsis">
                  {visibleParagraphs.map((para, i) => (
                    <p key={i}>{para}</p>
                  ))}
                </div>
              </section>
            )}
            {facts.length > 0 && (
              <dl className="detail-section detail-facts">
                {facts.map(([label, value]) => (
                  <div key={label}>
                    <dt>{label}</dt>
                    <dd translate={label === "ISBN" ? "no" : undefined}>
                      {value}
                    </dd>
                  </div>
                ))}
              </dl>
            )}
            {onDeleteHistory && (
              <div className="detail-section">
                <Button
                  type="button"
                  variant="danger"
                  size="sm"
                  disabled={!!busy}
                  aria-haspopup="dialog"
                  onClick={() => onDeleteHistory(b)}
                >
                  <Trash2 size={15} aria-hidden="true" />
                  {t("Delete history entry", "删除此记录")}
                </Button>
              </div>
            )}
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
