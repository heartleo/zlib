import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import * as Dialog from "@radix-ui/react-dialog";
import {
  BookOpen,
  ChevronDown,
  ChevronUp,
  Copy,
  Download,
  HardDrive,
  Heart,
  LoaderCircle,
  Search,
  Send,
  ShieldCheck,
  Smartphone,
  Star,
  Trash2,
  X,
} from "lucide-react";
import {
  api,
  client,
  handle,
  isBookFavorited,
  msg,
  request,
  toast,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Settings,
} from "../api";
import { formatBadgeClass, formatSynopsis } from "../lib/catalog";
import { BookCover } from "./BookCover";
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
  const nav = useNavigate();
  const id = encodeURIComponent(book.id);
  const detail = useAPI<Book>("book/" + id);
  const favIDs = useFavoriteIDs(s.signedIn);
  const b: Book = { ...book, ...(detail.data || {}) };
  if (!b.cover && book.cover) b.cover = book.cover;
  if (!b.date && book.date) b.date = book.date;

  const liked = isBookFavorited(b.id, favIDs.data, saved);
  const [busy, setBusy] = useState("");
  const [expanded, setExpanded] = useState(false);

  async function action(target: string) {
    setBusy(target);
    try {
      if (target === "favorite") {
        await api("favorite/" + id, { add: !liked });
        toast(
          liked
            ? t("Removed from favorites", "已取消收藏")
            : t("Saved to favorites on this server", "已收藏到此服务器"),
        );
        await Promise.all([
          client.invalidateQueries({ queryKey: ["favorites/ids"] }),
          client.invalidateQueries({
            predicate: (q) =>
              String(q.queryKey[0]).startsWith("books/favorites"),
          }),
        ]);
        return;
      }
      const r = await request("download/" + id, { target });
      if (target === "browser") {
        const cd = r.headers.get("content-disposition") || "";
        const link = document.createElement("a");
        link.href = URL.createObjectURL(await r.blob());
        link.download =
          decodeURIComponent(
            cd.match(/filename\*=UTF-8''([^;]+)/i)?.[1] || "",
          ) ||
          cd.match(/filename="?([^";]+)/)?.[1] ||
          b.name;
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 30000);
      } else {
        const result = await r.json();
        toast(
          result.path
            ? t(`Saved to ${result.path}`, `已保存至 ${result.path}`)
            : t("Sent successfully", "发送成功"),
        );
        if (target === "server") {
          client.invalidateQueries({ queryKey: ["files"] });
        }
      }
      client.invalidateQueries({ queryKey: ["profile"] });
      client.invalidateQueries({
        predicate: (q) => String(q.queryKey[0]).startsWith("books/history"),
      });
    } catch (e) {
      handle(e);
    } finally {
      setBusy("");
    }
  }

  function searchAuthor(author: string) {
    close();
    nav("/search?q=" + encodeURIComponent(author));
  }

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
  const categories = (b.categories || "")
    .split(/[;,]/)
    .map((x) => x.trim())
    .filter(Boolean);
  const kindleReady = Boolean(s.options.Kindle.to && s.configured.SMTP);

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
            const slice =
              p.length > 380 ? p.slice(0, 380).trimEnd() + "…" : p;
            out.push(slice);
            used += slice.length;
          }
          return out.length ? out : [paragraphs[0]];
        })()
      : paragraphs;

  return (
    <Dialog.Root open onOpenChange={(v) => !v && close()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content className="modal-center detail-modal">
          <div className="detail-topbar">
            <div className="flex min-w-0 items-center gap-2.5">
              <span className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-[var(--muted-soft)]">
                <BookOpen size={14} aria-hidden="true" />
                {t("Book Details", "图书详情")}
              </span>
              <button
                type="button"
                className="pill-btn tabular"
                translate="no"
                onClick={copyID}
                aria-label={t(`Copy book ID ${b.id}`, `复制图书 ID ${b.id}`)}
              >
                <Copy size={11} aria-hidden="true" />
                <span>{b.id}</span>
              </button>
            </div>
            <Dialog.Close
              className="detail-close-btn"
              aria-label={t("Close", "关闭")}
            >
              <X size={18} aria-hidden="true" />
            </Dialog.Close>
          </div>

          <div className="detail-body">
            <div className="detail-grid">
              {/* Left column: Cover & Primary actions */}
              <div className="detail-cover-col">
                <BookCover book={b} />
                <Button
                  type="button"
                  variant="default"
                  disabled={!!busy}
                  onClick={() => action("browser")}
                >
                  {busy === "browser" ? (
                    <LoaderCircle
                      size={16}
                      className="animate-spin"
                      aria-hidden="true"
                    />
                  ) : (
                    <Download size={16} aria-hidden="true" />
                  )}
                  {t("Download", "浏览器下载")}
                </Button>

                <div className="detail-action-grid">
                  <Button
                    type="button"
                    variant={liked ? "subtle" : "outline"}
                    size="sm"
                    className="whitespace-nowrap px-2.5"
                    disabled={!!busy}
                    onClick={() => action("favorite")}
                  >
                    {busy === "favorite" ? (
                      <LoaderCircle
                        size={14}
                        className="animate-spin"
                        aria-hidden="true"
                      />
                    ) : (
                      <Heart
                        size={14}
                        aria-hidden="true"
                        fill={liked ? "currentColor" : "none"}
                      />
                    )}
                    {liked ? t("Favorited", "已收藏") : t("Favorite", "收藏")}
                  </Button>

                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="whitespace-nowrap px-2.5"
                    disabled={!!busy}
                    onClick={() => action("server")}
                  >
                    {busy === "server" ? (
                      <LoaderCircle
                        size={14}
                        className="animate-spin"
                        aria-hidden="true"
                      />
                    ) : (
                      <HardDrive size={14} aria-hidden="true" />
                    )}
                    {t("Save copy", "存到服务器")}
                  </Button>

                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="whitespace-nowrap px-2.5"
                    disabled={!!busy}
                    onClick={() => action("kindle")}
                  >
                    {busy === "kindle" ? (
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
                    className="whitespace-nowrap px-2.5"
                    disabled={!!busy}
                    onClick={() => action("weread")}
                  >
                    {busy === "weread" ? (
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
                </div>

                {onDeleteHistory && (
                  <Button
                    type="button"
                    variant="danger"
                    size="sm"
                    disabled={!!busy}
                    onClick={() => onDeleteHistory(b)}
                  >
                    <Trash2 size={14} aria-hidden="true" />
                    {t("Delete history entry", "删除此记录")}
                  </Button>
                )}
              </div>

              {/* Center column: Title, authors, badges, synopsis */}
              <div className="detail-main-col">
                <div>
                  <Dialog.Title className="text-[22px] font-bold leading-snug text-[var(--text-strong)]">
                    {b.name}
                  </Dialog.Title>
                  <Dialog.Description asChild>
                    <div className="detail-authors">
                      {b.authors?.length ? (
                        <>
                          <span className="detail-authors-prefix">
                            {t("by", "作者")}
                          </span>
                          {b.authors.map((author) => (
                            <button
                              key={author}
                              type="button"
                              className="detail-author-btn"
                              onClick={() => searchAuthor(author)}
                            >
                              <Search
                                size={12}
                                className="mt-[3px] shrink-0 text-[var(--muted)]"
                                aria-hidden="true"
                              />
                              <span>{author}</span>
                            </button>
                          ))}
                        </>
                      ) : (
                        <span className="detail-authors-prefix">
                          {t("Unknown author", "未知作者")}
                        </span>
                      )}
                    </div>
                  </Dialog.Description>
                </div>

                <div className="chip-row">
                  {ext && (
                    <span
                      translate="no"
                      className={`fmt-pill ${formatBadgeClass(ext)}`}
                    >
                      {ext}
                    </span>
                  )}
                  {rating && (
                    <span
                      className="pill-link tabular"
                      title={t("Reader rating", "读者评分")}
                      translate="no"
                    >
                      <Star
                        size={12}
                        className="text-amber-400"
                        fill="currentColor"
                        aria-hidden="true"
                      />
                      {rating}
                    </span>
                  )}
                  {qualityLabel && (
                    <span
                      className="pill-link tabular"
                      title={t("File quality score", "文件质量评分")}
                    >
                      <ShieldCheck
                        size={12}
                        className="text-[var(--success)]"
                        aria-hidden="true"
                      />
                      {qualityLabel}
                    </span>
                  )}
                  {b.year && b.year !== "0" && (
                    <span className="pill-link tabular">{b.year}</span>
                  )}
                  {b.language && <span className="pill-link">{b.language}</span>}
                  {b.pages && (
                    <span className="pill-link tabular">
                      {b.pages} {t("pages", "页")}
                    </span>
                  )}
                </div>

                {categories.length > 0 && (
                  <div className="chip-row">
                    {categories.map((cat) => (
                      <span
                        key={cat}
                        className="rounded-md border border-[var(--line)] bg-[var(--soft)] px-2 py-0.5 text-xs text-[var(--muted)]"
                      >
                        {cat}
                      </span>
                    ))}
                  </div>
                )}

                {detail.isLoading && !b.description && (
                  <div className="detail-panel flex items-center gap-2 text-xs text-[var(--muted)]">
                    <LoaderCircle
                      size={14}
                      className="animate-spin"
                      aria-hidden="true"
                    />
                    {t("Loading full metadata…", "正在加载完整元数据…")}
                  </div>
                )}

                {detail.error && <p role="alert">{msg(detail.error.message)}</p>}

                <div className="detail-panel">
                  <div className="detail-panel-head">
                    <div className="detail-panel-title">
                      {t("Synopsis", "图书简介")}
                    </div>
                    {canCollapse && (
                      <button
                        type="button"
                        className="inline-flex items-center gap-1 text-xs font-semibold text-[var(--accent-text)] hover:underline"
                        onClick={() => setExpanded((v) => !v)}
                      >
                        {expanded
                          ? t("Show less", "收起")
                          : t("Show more", "展开全部")}
                        {expanded ? (
                          <ChevronUp size={13} aria-hidden="true" />
                        ) : (
                          <ChevronDown size={13} aria-hidden="true" />
                        )}
                      </button>
                    )}
                  </div>
                  <div className="detail-synopsis">
                    {visibleParagraphs.length > 0 ? (
                      visibleParagraphs.map((para, i) => <p key={i}>{para}</p>)
                    ) : (
                      <p className="text-[var(--muted)]">
                        {t(
                          "No synopsis provided for this edition.",
                          "此版本暂无简介。",
                        )}
                      </p>
                    )}
                  </div>
                </div>

                {b.authors?.[0] && (
                  <div className="chip-row">
                    <Button
                      type="button"
                      variant="outline"
                      size="xs"
                      onClick={() => searchAuthor(b.authors![0])}
                    >
                      <Search size={12} aria-hidden="true" />
                      {t("More by author", "搜索同作者")}
                    </Button>
                  </div>
                )}
              </div>

              {/* Right column: Metadata & Delivery status */}
              <div className="detail-meta-col">
                <div className="detail-panel">
                  <div className="detail-panel-title">
                    {t("Details", "版本信息")}
                  </div>
                  <dl>
                    {(
                      [
                        [t("Publisher", "出版社"), b.publisher],
                        [
                          t("Year", "出版年份"),
                          b.year && b.year !== "0" ? b.year : "",
                        ],
                        [t("Edition", "版次"), b.edition],
                        [t("Language", "语言"), b.language],
                        [t("Pages", "页数"), b.pages],
                        ["ISBN", b.isbn_13 || b.isbn || b.isbn_10],
                        [
                          t("File", "文件"),
                          [ext, b.size].filter(Boolean).join(" · "),
                        ],
                        [t("Downloaded", "下载日期"), b.date],
                      ] as const
                    ).map(
                      ([k, v]) =>
                        v && (
                          <div key={k}>
                            <dt>{k}</dt>
                            <dd
                              className="tabular"
                              translate={k === "ISBN" ? "no" : undefined}
                            >
                              {v}
                            </dd>
                          </div>
                        ),
                    )}
                  </dl>
                </div>

                <div className="detail-panel">
                  <div className="detail-panel-title">
                    {t("Delivery Targets", "发送目标")}
                  </div>
                  <div className="hub-list">
                    <Link className="hub-row" to="/files" onClick={close}>
                      <span>{t("Server library", "服务器书库")}</span>
                      <span className="status-dot ok">
                        <span className="status-dot-label">
                          {s.options.Folder || t("Root", "根目录")}
                        </span>
                      </span>
                    </Link>
                    <Link
                      className="hub-row"
                      to="/settings/kindle"
                      onClick={close}
                    >
                      <span>Kindle</span>
                      <span className={`status-dot ${kindleReady ? "ok" : ""}`}>
                        <span
                          className="status-dot-label"
                          title={kindleReady ? s.options.Kindle.to : undefined}
                        >
                          {kindleReady
                            ? s.options.Kindle.to
                            : t("Configure", "未配置")}
                        </span>
                      </span>
                    </Link>
                    <Link
                      className="hub-row"
                      to="/settings/weread"
                      onClick={close}
                    >
                      <span>{t("WeRead", "微信读书")}</span>
                      <span className={`status-dot ${s.weRead ? "ok" : ""}`}>
                        <span className="status-dot-label">
                          {s.weRead
                            ? t("Connected", "已授权")
                            : t("Connect", "未授权")}
                        </span>
                      </span>
                    </Link>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
