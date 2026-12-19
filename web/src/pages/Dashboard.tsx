import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  ArrowRight,
  BookOpen,
  Compass,
  FolderOpen,
  Gauge,
  LayoutGrid,
  List,
  Search,
  Sparkles,
} from "lucide-react";
import {
  api,
  client,
  handle,
  isBookFavorited,
  msg,
  pushRecentSearch,
  readRecentSearches,
  toast,
  ui,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Feed,
  type Profile,
  type Settings,
} from "../api";
import { formatBadgeClass, QUICK_FORMATS } from "../lib/catalog";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { Button } from "../components/ui/button";

function greetingKey(): ["morning" | "afternoon" | "evening", string, string] {
  const h = new Date().getHours();
  if (h < 12) return ["morning", "Good morning", "早上好"];
  if (h < 18) return ["afternoon", "Good afternoon", "下午好"];
  return ["evening", "Good evening", "晚上好"];
}

function ShelfRow({
  feed,
  title,
  view,
  s,
  onOpen,
}: {
  feed: "popular" | "recommended";
  title: string;
  view: string;
  s: Settings;
  onOpen: (b: Book) => void;
}) {
  const t = useT();
  const query = useAPI<Feed>("books/" + feed + "?page=1");
  const favIDs = useFavoriteIDs(s.signedIn);
  const data = query.data;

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

  return (
    <section className="collection">
      <div className="section-head">
        <h2>{title}</h2>
        <Link className="more" to={"/" + feed}>
          {t("See all", "查看全部")}
          <ArrowRight size={15} aria-hidden="true" />
        </Link>
      </div>
      {query.isLoading ? (
        <div className="books">
          {Array.from({ length: 6 }, (_, i) => (
            <div className="cover animate-pulse" key={i} />
          ))}
        </div>
      ) : query.error ? (
        <div className="empty">
          <p>{msg(query.error.message)}</p>
          <Button variant="outline" onClick={() => query.refetch()}>
            {t("Retry", "重试")}
          </Button>
        </div>
      ) : !data?.books.length ? (
        <div className="empty">
          <BookOpen aria-hidden="true" />
          <p>{t("No books found", "暂无图书")}</p>
        </div>
      ) : (
        <div className={"books " + view + " preview"}>
          {data.books.slice(0, 6).map((b, i) => (
            <BookCard
              key={b.id + i}
              book={b}
              view={view}
              favorited={isBookFavorited(b.id, favIDs.data, false)}
              onOpen={onOpen}
              onToggleFavorite={toggleFav}
            />
          ))}
        </div>
      )}
    </section>
  );
}

export function Dashboard({
  s,
  profile,
}: {
  s: Settings;
  profile?: Profile;
}) {
  const t = useT();
  const nav = useNavigate();
  const view = ui((st) => st.view);
  const [selected, setSelected] = useState<Book>();
  const [q, setQ] = useState("");
  const recent = readRecentSearches().slice(0, 4);
  const [, greetEn, greetZh] = greetingKey();

  const remaining = profile?.daily_remaining ?? 0;
  const allowed = Math.max(1, profile?.daily_allowed ?? 10);
  const pct = profile?.quota_known
    ? Math.min(100, Math.max(0, Math.round((remaining / allowed) * 100)))
    : 0;
  const kindleReady = Boolean(s.options.Kindle.to && s.configured.SMTP);

  function submitSearch(e: FormEvent) {
    e.preventDefault();
    const clean = q.trim();
    if (!clean) {
      nav("/search");
      return;
    }
    pushRecentSearch(clean);
    nav("/search?q=" + encodeURIComponent(clean));
  }

  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <div className="page-icon">
            <Compass size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>
              {t(greetEn, greetZh)}
              {profile?.name ? (
                <>
                  {", "}
                  <span className="text-[var(--accent-text)]">
                    {profile.name}
                  </span>
                </>
              ) : null}
            </h1>
            <div className="page-sub">
              {s.domain
                ? t(`Connected to ${s.domain}`, `当前镜像：${s.domain}`)
                : t("Discover your Z-Library collection", "探索你的数字书库")}
            </div>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => ui.setState({ paletteOpen: true })}
          >
            <Search size={14} aria-hidden="true" />
            {t("Quick Jump", "快速跳转")}
            <span className="toolbar-kbd" translate="no">
              ⌘K
            </span>
          </Button>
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
      </div>

      {/* BookOrbit Bento Overview */}
      <div className="bento-grid">
        <div className="glass-card bento-card">
          <div className="bento-label">
            <span>
              <Search size={13} aria-hidden="true" />
              {t("Search Library", "搜索书库")}
            </span>
            <Link className="more text-xs" to="/search">
              {t("Advanced filters", "高级筛选")}
              <ArrowRight size={13} aria-hidden="true" />
            </Link>
          </div>
          <form className="quick-search-form" onSubmit={submitSearch}>
            <input
              type="text"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={t("Title, author, or ISBN…", "输入书名、作者或 ISBN…")}
              aria-label={t("Quick search query", "快速搜索关键词")}
            />
            <Button type="submit">{t("Search", "搜索")}</Button>
          </form>
          <div className="chip-row">
            {QUICK_FORMATS.slice(0, 4).map((fmt) => (
              <Link
                key={fmt}
                to={`/search?format=${fmt}&custom=1`}
                className="pill-link"
                translate="no"
              >
                <span className={`fmt-pill ${formatBadgeClass(fmt)}`}>
                  {fmt.toUpperCase()}
                </span>
              </Link>
            ))}
            {recent.map((term) => (
              <Link
                key={term}
                to={"/search?q=" + encodeURIComponent(term)}
                className="pill-link"
              >
                {term}
              </Link>
            ))}
          </div>
        </div>

        <div className="glass-card bento-card">
          <div className="bento-label">
            <span>
              <Gauge size={13} aria-hidden="true" />
              {t("Daily Quota", "今日额度")}
            </span>
            <Link className="more text-xs" to="/settings/account">
              {t("Account", "账号")}
            </Link>
          </div>
          {profile?.quota_known ? (
            <>
              <div className="quota-hero">
                <strong className="tabular">{remaining}</strong>
                <span className="text-xs text-[var(--muted)] tabular">
                  {t(
                    `of ${profile.daily_allowed} downloads left today`,
                    `今日剩余 / 共 ${profile.daily_allowed} 次`,
                  )}
                </span>
              </div>
              <div className="quota-bar" aria-hidden="true">
                <span style={{ width: `${pct}%` }} />
              </div>
              <small className="truncate">
                {profile.email || profile.name || "Z-Library"}
              </small>
            </>
          ) : (
            <p className="text-xs">
              {t(
                "Quota metrics appear once your Z-Library profile responds.",
                "连接账号后显示今日下载额度。",
              )}
            </p>
          )}
        </div>

        <div className="glass-card bento-card">
          <div className="bento-label">
            <span>
              <Sparkles size={13} aria-hidden="true" />
              {t("Reading & Delivery", "阅读与发送")}
            </span>
            <Link className="more text-xs" to="/files">
              <FolderOpen size={13} aria-hidden="true" />
              {t("Files", "文件")}
            </Link>
          </div>
          <div className="hub-list">
            <Link className="hub-row" to="/settings/opds">
              <span>OPDS 1.2</span>
              <span className={`status-dot ${s.options.OPDS ? "ok" : ""}`}>
                {s.options.OPDS ? t("Enabled", "已启用") : t("Off", "未启用")}
              </span>
            </Link>
            <Link className="hub-row" to="/settings/kindle">
              <span>Kindle SMTP</span>
              <span className={`status-dot ${kindleReady ? "ok" : ""}`}>
                {kindleReady ? t("Ready", "就绪") : t("Setup", "未配置")}
              </span>
            </Link>
            <Link className="hub-row" to="/settings/weread">
              <span>{t("WeRead", "微信读书")}</span>
              <span className={`status-dot ${s.weRead ? "ok" : ""}`}>
                {s.weRead ? t("Connected", "已授权") : t("Connect", "未授权")}
              </span>
            </Link>
          </div>
        </div>
      </div>

      <ShelfRow
        feed="popular"
        title={t("Popular now", "热门图书")}
        view={view}
        s={s}
        onOpen={setSelected}
      />
      <ShelfRow
        feed="recommended"
        title={t("Picked for you", "为你推荐")}
        view={view}
        s={s}
        onOpen={setSelected}
      />

      {selected && (
        <BookDetailModal
          book={selected}
          s={s}
          saved={false}
          close={() => setSelected(undefined)}
        />
      )}
    </>
  );
}
