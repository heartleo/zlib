import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { Link, useSearchParams } from "react-router-dom";
import {
  Activity,
  ArrowUpDown,
  BookOpen,
  ChevronLeft,
  ChevronRight,
  Clock,
  LayoutGrid,
  List,
  RotateCcw,
  Save,
  Search,
  SlidersHorizontal,
  X,
} from "lucide-react";
import {
  api,
  client,
  handle,
  isBookFavorited,
  msg,
  pushRecentSearch,
  clearRecentSearches,
  readRecentSearches,
  refresh,
  toast,
  ui,
  useAPI,
  useFavoriteIDs,
  useT,
  type Book,
  type Feed,
  type Settings,
} from "../api";
import {
  formatBadgeClass,
  languageLabel,
  PAGE_SIZES,
  parseCsvList,
  QUICK_FORMATS,
  SEARCH_FORMATS,
  SEARCH_LANGUAGES,
  SEARCH_SORTS,
  sortLabel,
  toggleListValue,
  validateYearRange,
} from "../lib/catalog";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { Button } from "../components/ui/button";

export function SearchPage({ s }: { s: Settings }) {
  const t = useT();
  const view = ui((st) => st.view);
  const [sp, setSp] = useSearchParams();
  const [selected, setSelected] = useState<Book>();
  const [showFilters, setShowFilters] = useState(false);
  const [recent, setRecent] = useState<string[]>(() => readRecentSearches());

  const custom = sp.has("custom") || sp.has("format") || sp.has("language") || sp.has("order") || sp.has("exact") || sp.has("from") || sp.has("to");
  const q = (sp.get("q") || "").trim();
  const formats = parseCsvList(
    sp.has("format")
      ? sp.get("format") || ""
      : custom
        ? ""
        : s.options.Format || "",
  );
  const languages = parseCsvList(
    sp.has("language")
      ? sp.get("language") || ""
      : custom
        ? ""
        : s.options.Language || "",
  );
  const order = sp.has("order")
    ? sp.get("order") || ""
    : custom
      ? ""
      : s.options.Order || "";
  const exact = sp.has("exact")
    ? sp.get("exact") === "true"
    : custom
      ? false
      : Boolean(s.options.Exact);
  const fromYear = sp.get("from") || "";
  const toYear = sp.get("to") || "";
  const page = Math.max(1, Number(sp.get("page") || "1") || 1);
  const countNum = Number(sp.get("count") || "24");
  const count = PAGE_SIZES.includes(countNum as (typeof PAGE_SIZES)[number])
    ? countNum
    : 24;

  const [draftQ, setDraftQ] = useState(q);
  const [draftFrom, setDraftFrom] = useState(fromYear);
  const [draftTo, setDraftTo] = useState(toYear);
  const [draftExact, setDraftExact] = useState(exact);
  const [yearError, setYearError] = useState("");
  const [jumpInput, setJumpInput] = useState(String(page));
  const latestSearchRef = useRef(sp.toString());

  useEffect(() => {
    latestSearchRef.current = sp.toString();
  }, [sp]);

  useEffect(() => {
    setDraftQ(q);
  }, [q]);

  useEffect(() => {
    setDraftFrom(fromYear);
    setDraftTo(toYear);
    setYearError("");
  }, [fromYear, toYear]);

  useEffect(() => {
    setDraftExact(exact);
  }, [exact]);

  useEffect(() => {
    setJumpInput(String(page));
  }, [page]);

  useEffect(() => {
    if (q) {
      setRecent(pushRecentSearch(q));
    }
  }, [q]);

  function updateSearch(patch: Record<string, string | null>, resetPage = true) {
    const next = new URLSearchParams(latestSearchRef.current);
    const prevCustom =
      next.has("custom") ||
      next.has("format") ||
      next.has("language") ||
      next.has("order") ||
      next.has("exact") ||
      next.has("from") ||
      next.has("to");
    next.set("custom", "1");
    if (!next.has("format") && !prevCustom && s.options.Format) {
      next.set("format", s.options.Format);
    }
    if (!next.has("language") && !prevCustom && s.options.Language) {
      next.set("language", s.options.Language);
    }
    if (!next.has("order") && !prevCustom && s.options.Order) {
      next.set("order", s.options.Order);
    }
    if (!next.has("exact") && !prevCustom && s.options.Exact) {
      next.set("exact", "true");
    }
    for (const [k, v] of Object.entries(patch)) {
      if (!v) next.delete(k);
      else next.set(k, v);
    }
    if (resetPage) next.delete("page");
    latestSearchRef.current = next.toString();
    setSp(next);
  }

  function submitQuery(e: FormEvent) {
    e.preventDefault();
    const err = validateYearRange(draftFrom, draftTo, t);
    if (err) {
      setYearError(err);
      setShowFilters(true);
      return;
    }
    setYearError("");
    updateSearch({
      q: draftQ.trim() || null,
      from: draftFrom.trim() || null,
      to: draftTo.trim() || null,
      exact: draftExact ? "true" : null,
    });
  }

  function resetAllFilters() {
    const next = new URLSearchParams();
    next.set("custom", "1");
    if (q) next.set("q", q);
    setDraftFrom("");
    setDraftTo("");
    setYearError("");
    setSp(next);
  }

  async function saveDefaults() {
    try {
      await api(
        "settings",
        {
          Options: {
            ...s.options,
            Format: formats.join(","),
            Language: languages.join(","),
            Order: order,
            Exact: exact,
          },
        },
        "PUT",
      );
      await refresh();
      toast(t("Search defaults saved", "已保存默认搜索筛选"));
    } catch (e) {
      handle(e);
    }
  }

  const apiParams = useMemo(() => {
    const p = new URLSearchParams({
      q,
      page: String(page),
      count: String(count),
      format: formats.join(","),
      language: languages.join(","),
      exact: String(exact),
      order,
    });
    if (fromYear) p.set("from", fromYear);
    if (toYear) p.set("to", toYear);
    return p.toString();
  }, [q, page, count, formats, languages, exact, order, fromYear, toYear]);

  const query = useAPI<Feed>("books/search?" + apiParams, q.length > 0);
  const favIDs = useFavoriteIDs(s.signedIn);
  const data = query.data;

  // Keyboard page navigation (← / →) when not typing
  useEffect(() => {
    if (!q || !data) return;
    const totalPages = data.total_pages || 1;
    function onKey(e: KeyboardEvent) {
      const tag = (e.target as HTMLElement | null)?.tagName;
      if (
        tag === "INPUT" ||
        tag === "TEXTAREA" ||
        tag === "SELECT" ||
        document.querySelector('[role="dialog"]')
      ) {
        return;
      }
      if (e.key === "ArrowLeft" && page > 1) {
        e.preventDefault();
        updateSearch({ page: String(page - 1) }, false);
      } else if (e.key === "ArrowRight" && page < totalPages) {
        e.preventDefault();
        updateSearch({ page: String(page + 1) }, false);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [q, data, page]);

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
          predicate: (qItem) =>
            String(qItem.queryKey[0]).startsWith("books/favorites"),
        }),
      ]);
    } catch (e) {
      handle(e);
    }
  }

  const activeFilterCount =
    formats.length +
    languages.length +
    (fromYear || toYear ? 1 : 0) +
    (exact ? 1 : 0) +
    (order ? 1 : 0) +
    (count !== 24 ? 1 : 0);

  const chips: Array<{ key: string; label: string; remove: () => void }> = [];
  if (fromYear && toYear) {
    chips.push({
      key: "year",
      label: `${fromYear}–${toYear}`,
      remove: () => updateSearch({ from: null, to: null }),
    });
  } else if (fromYear) {
    chips.push({
      key: "from",
      label: t(`From ${fromYear}`, `${fromYear} 年起`),
      remove: () => updateSearch({ from: null }),
    });
  } else if (toYear) {
    chips.push({
      key: "to",
      label: t(`Until ${toYear}`, `截至 ${toYear} 年`),
      remove: () => updateSearch({ to: null }),
    });
  }
  for (const lang of languages) {
    chips.push({
      key: "lang-" + lang,
      label: languageLabel(lang, t),
      remove: () =>
        updateSearch({
          language: toggleListValue(languages, lang).join(",") || null,
        }),
    });
  }
  for (const fmt of formats) {
    chips.push({
      key: "fmt-" + fmt,
      label: fmt.toUpperCase(),
      remove: () =>
        updateSearch({
          format: toggleListValue(formats, fmt).join(",") || null,
        }),
    });
  }
  if (exact) {
    chips.push({
      key: "exact",
      label: t("Exact match", "精确匹配"),
      remove: () => updateSearch({ exact: null }),
    });
  }
  if (order) {
    chips.push({
      key: "order",
      label: sortLabel(order, t),
      remove: () => updateSearch({ order: null }),
    });
  }
  if (count !== 24) {
    chips.push({
      key: "count",
      label: t(`${count} per page`, `每页 ${count} 本`),
      remove: () => updateSearch({ count: null }),
    });
  }

  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <div className="page-icon">
            <Search size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>
              {q ? t("Search results", "搜索结果") : t("Search books", "搜索图书")}
            </h1>
            <div className="page-sub tabular">
              {q && data
                ? t(
                    `“${q}” · Page ${page} of ${data.total_pages || 1} · ${data.books.length} books`,
                    `“${q}” · 第 ${page} / ${data.total_pages || 1} 页 · 当前 ${data.books.length} 本`,
                  )
                : t(
                    "Filter by format, language, year range, exact phrase, and sort order",
                    "支持格式、语言、年份区间、精确短语和排序组合筛选",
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

      {/* BookOrbit Unified Search & Filter Toolbar */}
      <form className="filter-toolbar" onSubmit={submitQuery}>
        <div className="filter-toolbar-row">
          <div className="filter-search-box">
            <Search size={15} aria-hidden="true" />
            <input
              type="text"
              value={draftQ}
              onChange={(e) => setDraftQ(e.target.value)}
              placeholder={t(
                "Search title, author, or ISBN…",
                "搜索书名、作者或 ISBN…",
              )}
              aria-label={t("Search query", "搜索关键词")}
            />
            {draftQ && (
              <button
                type="button"
                className="clear-input-btn"
                aria-label={t("Clear query", "清空关键词")}
                onClick={() => {
                  setDraftQ("");
                  if (q) updateSearch({ q: null });
                }}
              >
                <X size={14} aria-hidden="true" />
              </button>
            )}
          </div>

          <div className="flex items-center gap-2">
            <ArrowUpDown
              size={14}
              className="text-[var(--muted)]"
              aria-hidden="true"
            />
            <select
              aria-label={t("Sort order", "排序方式")}
              className="!w-auto min-w-[148px]"
              value={order}
              onChange={(e) => updateSearch({ order: e.target.value || null })}
            >
              {SEARCH_SORTS.map(([val, en, cn]) => (
                <option key={val} value={val}>
                  {t(en, cn)}
                </option>
              ))}
            </select>
          </div>

          <Button
            type="button"
            variant={showFilters ? "subtle" : "outline"}
            onClick={() => setShowFilters((v) => !v)}
            aria-expanded={showFilters}
          >
            <SlidersHorizontal size={15} aria-hidden="true" />
            {t("Filters", "筛选器")}
            {activeFilterCount > 0 && (
              <span className="tabular rounded-full bg-[var(--accent-solid)] px-1.5 py-0.5 text-[11px] font-bold text-white">
                {activeFilterCount}
              </span>
            )}
          </Button>

          <Button type="submit">{t("Search", "搜索")}</Button>
        </div>

        {/* Quick Format Bar */}
        {!showFilters && (
          <div className="format-pills-scroll">
            <span className="mr-1 text-[11px] font-semibold uppercase tracking-wider text-[var(--muted-soft)]">
              {t("Format", "格式")}
            </span>
            <button
              type="button"
              className="fmt-filter-pill"
              aria-pressed={formats.length === 0}
              onClick={() => updateSearch({ format: null })}
            >
              {t("All", "全部")}
            </button>
            {QUICK_FORMATS.map((fmt) => {
              const active = formats.includes(fmt);
              return (
                <button
                  key={fmt}
                  type="button"
                  translate="no"
                  className="fmt-filter-pill"
                  aria-pressed={active}
                  onClick={() =>
                    updateSearch({
                      format: toggleListValue(formats, fmt).join(",") || null,
                    })
                  }
                >
                  <span className={`fmt-pill ${formatBadgeClass(fmt)}`}>
                    {fmt.toUpperCase()}
                  </span>
                </button>
              );
            })}
          </div>
        )}

        {/* Expandable Advanced Filter Drawer (100% TUI SearchForm parity) */}
        {showFilters && (
          <div className="adv-filters-panel">
            <div className="adv-filter-section">
              <div className="adv-filter-label">
                {t("All formats (multi-select)", "全部格式（可多选）")}
              </div>
              <div className="chip-row">
                {SEARCH_FORMATS.map((fmt) => {
                  const active = formats.includes(fmt);
                  return (
                    <button
                      key={fmt}
                      type="button"
                      translate="no"
                      className="fmt-filter-pill"
                      aria-pressed={active}
                      onClick={() =>
                        updateSearch({
                          format: toggleListValue(formats, fmt).join(",") || null,
                        })
                      }
                    >
                      <span className={`fmt-pill ${formatBadgeClass(fmt)}`}>
                        {fmt.toUpperCase()}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="adv-filter-section">
              <div className="adv-filter-label">
                {t("Languages (multi-select)", "图书语言（可多选）")}
              </div>
              <div className="chip-row">
                <button
                  type="button"
                  className="pill-btn"
                  aria-pressed={languages.length === 0}
                  onClick={() => updateSearch({ language: null })}
                >
                  {t("Any language", "不限语言")}
                </button>
                {SEARCH_LANGUAGES.map(([code, en, cn]) => (
                  <button
                    key={code}
                    type="button"
                    className="pill-btn"
                    aria-pressed={languages.includes(code)}
                    onClick={() =>
                      updateSearch({
                        language:
                          toggleListValue(languages, code).join(",") || null,
                      })
                    }
                  >
                    {t(en, cn)}
                  </button>
                ))}
              </div>
            </div>

            <div className="adv-grid-2">
              <div className="adv-filter-section">
                <div className="adv-filter-label">
                  {t("Publication year", "出版年份区间")}
                </div>
                <div className="year-inputs">
                  <input
                    aria-label={t("From year", "起始年份")}
                    type="number"
                    min={1000}
                    max={9999}
                    placeholder={t("From…", "起始年份…")}
                    value={draftFrom}
                    onChange={(e) => {
                      setDraftFrom(e.target.value);
                      setYearError("");
                    }}
                  />
                  <span className="text-[var(--muted)]">–</span>
                  <input
                    aria-label={t("To year", "结束年份")}
                    type="number"
                    min={1000}
                    max={9999}
                    placeholder={t("To…", "结束年份…")}
                    value={draftTo}
                    onChange={(e) => {
                      setDraftTo(e.target.value);
                      setYearError("");
                    }}
                  />
                  <button
                    type="button"
                    className="pill-btn"
                    onClick={() => {
                      setDraftFrom("2020");
                      setDraftTo("");
                      setYearError("");
                      updateSearch({ from: "2020", to: null });
                    }}
                  >
                    2020+
                  </button>
                  <button
                    type="button"
                    className="pill-btn"
                    onClick={() => {
                      setDraftFrom("2010");
                      setDraftTo("2019");
                      setYearError("");
                      updateSearch({ from: "2010", to: "2019" });
                    }}
                  >
                    2010–2019
                  </button>
                </div>
                {yearError && <p role="alert">{yearError}</p>}
              </div>

              <div className="adv-filter-section">
                <div className="adv-filter-label">
                  {t("Matching & Page size", "匹配模式与每页数量")}
                </div>
                <div className="flex flex-wrap items-center gap-4">
                  <label className="check">
                    <input
                      type="checkbox"
                      checked={draftExact}
                      onChange={(e) => {
                        const checked = e.target.checked;
                        setDraftExact(checked);
                        updateSearch({
                          exact: checked ? "true" : null,
                        });
                      }}
                    />
                    {t("Exact phrase match", "精确短语匹配")}
                  </label>

                  <div className="chip-row">
                    {PAGE_SIZES.map((sz) => (
                      <button
                        key={sz}
                        type="button"
                        className="pill-btn tabular"
                        aria-pressed={count === sz}
                        onClick={() =>
                          updateSearch({ count: sz === 24 ? null : String(sz) })
                        }
                      >
                        {sz}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--line)] pt-3">
              <div className="flex flex-wrap items-center gap-2">
                <Button type="submit" size="sm">
                  {t("Apply filters", "应用筛选")}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={resetAllFilters}
                >
                  <RotateCcw size={13} aria-hidden="true" />
                  {t("Reset", "重置")}
                </Button>
              </div>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={saveDefaults}
              >
                <Save size={13} aria-hidden="true" />
                {t("Save as default", "设为默认筛选")}
              </Button>
            </div>
          </div>
        )}
      </form>

      {/* Active Filter Chips */}
      {chips.length > 0 && (
        <div className="active-chips-bar">
          {chips.map((chip) => (
            <button
              key={chip.key}
              type="button"
              className="filter-chip"
              onClick={chip.remove}
            >
              <span>{chip.label}</span>
              <X size={12} aria-hidden="true" />
            </button>
          ))}
          <Button
            type="button"
            variant="ghost"
            size="xs"
            onClick={resetAllFilters}
          >
            {t("Clear all", "清除全部")}
          </Button>
        </div>
      )}

      {/* Results / Empty / Launchpad */}
      {!q ? (
        <div className="glass-card flex flex-col gap-5 p-6">
          <div>
            <h2>{t("Start a search", "开始搜索")}</h2>
            <p className="mt-1 text-sm">
              {t(
                "Enter a title, author, or ISBN above, or pick a recent search.",
                "在上方输入书名、作者或 ISBN，或点击最近搜索记录。",
              )}
            </p>
          </div>
          {recent.length > 0 && (
            <div>
              <div className="mb-2 flex items-center justify-between">
                <span className="adv-filter-label flex items-center gap-1.5">
                  <Clock size={12} aria-hidden="true" />
                  {t("Recent searches", "最近搜索")}
                </span>
                <Button
                  type="button"
                  variant="ghost"
                  size="xs"
                  onClick={() => setRecent(clearRecentSearches())}
                >
                  {t("Clear history", "清空记录")}
                </Button>
              </div>
              <div className="chip-row">
                {recent.map((term) => (
                  <button
                    key={term}
                    type="button"
                    className="pill-btn"
                    onClick={() => {
                      setDraftQ(term);
                      updateSearch({ q: term });
                    }}
                  >
                    <Search size={12} aria-hidden="true" />
                    {term}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      ) : query.isLoading ? (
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
      ) : !data?.books.length ? (
        <div className="empty">
          <BookOpen aria-hidden="true" />
          <p>
            {t(
              `No books found for “${q}”.`,
              `未找到与“${q}”匹配的图书。`,
            )}
          </p>
          {chips.length > 0 && (
            <Button variant="outline" onClick={resetAllFilters}>
              <RotateCcw size={14} aria-hidden="true" />
              {t("Loosen filters", "放宽筛选条件")}
            </Button>
          )}
        </div>
      ) : (
        <>
          <div className={"books " + view}>
            {data.books.map((b, i) => (
              <BookCard
                key={b.id + i}
                book={b}
                view={view}
                favorited={isBookFavorited(b.id, favIDs.data, false)}
                onOpen={setSelected}
                onToggleFavorite={toggleFav}
              />
            ))}
          </div>

          {(page > 1 || (data.total_pages || 0) > 1) && (
            <div className="pager">
              <Button
                aria-label={t("Previous page", "上一页")}
                variant="outline"
                size="sm"
                disabled={page <= 1}
                onClick={() => updateSearch({ page: String(page - 1) }, false)}
              >
                <ChevronLeft size={16} aria-hidden="true" />
                {t("Prev", "上一页")}
              </Button>

              <span className="tabular text-sm text-[var(--muted)]">
                {t(
                  `Page ${page} of ${data.total_pages || page}`,
                  `第 ${page} / ${data.total_pages || page} 页`,
                )}
              </span>

              <Button
                aria-label={t("Next page", "下一页")}
                variant="outline"
                size="sm"
                disabled={page >= (data.total_pages || 1)}
                onClick={() => updateSearch({ page: String(page + 1) }, false)}
              >
                {t("Next", "下一页")}
                <ChevronRight size={16} aria-hidden="true" />
              </Button>

              {(data.total_pages || 1) > 2 && (
                <form
                  className="pager-jump"
                  onSubmit={(e) => {
                    e.preventDefault();
                    const n = Math.min(
                      data.total_pages || 1,
                      Math.max(1, Number(jumpInput) || 1),
                    );
                    updateSearch({ page: String(n) }, false);
                  }}
                >
                  <input
                    type="number"
                    min={1}
                    max={data.total_pages || 1}
                    value={jumpInput}
                    onChange={(e) => setJumpInput(e.target.value)}
                    aria-label={t("Jump to page", "跳转到页码")}
                  />
                  <Button type="submit" variant="ghost" size="xs">
                    {t("Go", "跳转")}
                  </Button>
                </form>
              )}
            </div>
          )}
        </>
      )}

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
