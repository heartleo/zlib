import { CollectionError } from "../components/CollectionError";
import { useBookSelection } from "../lib/useBookSelection";
import { Illustration } from "@/components/Illustration";
import { BooksSkeleton } from "../components/BooksSkeleton";
import { ViewSwitch } from "../components/ViewSwitch";
import { useEffect, useState, type FormEvent } from "react";
import { useSearchParams } from "react-router-dom";
import {
  ChevronLeft,
  ChevronRight,
  Clock,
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
  pushRecentSearch,
  clearRecentSearches,
  readRecentSearches,
  toast,
  ui,
  useAPI,
  useFavoriteIDs,
  useT,
  type Feed,
  type Settings,
} from "../api";
import {
  languageLabel,
  PAGE_SIZES,
  parseCsvList,
  QUICK_FORMATS,
  SEARCH_FORMATS,
  SEARCH_LANGUAGES,
  SEARCH_SORTS,
  searchParams,
  sortLabel,
  toggleListValue,
  validateYearRange,
} from "../lib/catalog";
import { BookCard } from "../components/BookCard";
import { BookDetailModal } from "../components/BookDetailModal";
import { Button } from "../components/ui/button";

function pageSize(params: URLSearchParams) {
  const count = Number(params.get("count"));
  return PAGE_SIZES.find((size) => size === count) ?? 24;
}

function searchRequest(params: URLSearchParams) {
  const request = new URLSearchParams({
    q: (params.get("q") || "").trim(),
    count: String(pageSize(params)),
    format: parseCsvList(params.get("format") || "").join(","),
    language: parseCsvList(params.get("language") || "").join(","),
    exact: String(params.get("exact") === "true"),
    order: params.get("order") || "",
  });
  for (const key of ["from", "to"]) {
    const year = params.get(key);
    if (year) request.set(key, year);
  }
  return request.toString();
}

export default function SearchPage({ s }: { s: Settings }) {
  const t = useT();
  const view = ui((st) => st.view);
  const writing = ui((st) => st.writingPreferences);
  const [sp, setSp] = useSearchParams();
  const [selected, setSelected] = useBookSelection();
  const [yearError, setYearError] = useState("");
  const showFilters = sp.has("advanced");
  function setShowFilters(show: boolean) {
    const next = new URLSearchParams(sp);
    if (show) next.set("advanced", "1");
    else next.delete("advanced");
    setSp(next, { replace: true });
  }
  useEffect(() => {
    if (yearError) document.getElementById("from-year")?.focus();
  }, [yearError, showFilters]);
  const [recent, setRecent] = useState<string[]>(() => readRecentSearches());

  // Only the applied URL drives results. Opening the panel does not start a new search.
  const applied = searchParams(sp.toString(), s.options);
  const apiParams = searchRequest(applied);
  const q = (sp.get("q") || "").trim();
  const page = Math.max(1, Number(sp.get("page") || "1") || 1);
  const [draft, setDraft] = useState<URLSearchParams>();
  const filters = draft ?? applied;
  const pending = draft && searchRequest(draft) !== apiParams;
  const draftQ = filters.get("q") || "";
  const formats = parseCsvList(filters.get("format") || "");
  const languages = parseCsvList(filters.get("language") || "");
  const order = filters.get("order") || "";
  const exact = filters.get("exact") === "true";
  const fromYear = filters.get("from") || "";
  const toYear = filters.get("to") || "";
  const count = pageSize(filters);
  const [jumpInput, setJumpInput] = useState(String(page));

  useEffect(() => {
    setDraft(undefined);
    setYearError("");
  }, [apiParams]);

  useEffect(() => {
    setJumpInput(String(page));
  }, [page]);

  useEffect(() => {
    if (q) {
      setRecent(pushRecentSearch(q));
    }
  }, [q]);

  function goToPage(number: number) {
    const next = new URLSearchParams(applied);
    next.set("custom", "1");
    next.set("page", String(number));
    setSp(next);
  }

  function apply(next: URLSearchParams, expand = false) {
    const err = validateYearRange(
      next.get("from") || "",
      next.get("to") || "",
      t,
    );
    if (err) {
      setDraft(next);
      setYearError(err);
      setShowFilters(true);
      return;
    }
    const term = next.get("q")?.trim();
    if (term) next.set("q", term);
    else next.delete("q");
    if (expand) next.set("advanced", "1");
    else next.delete("advanced");
    next.set("custom", "1");
    next.delete("page");
    setDraft(undefined);
    setYearError("");
    setSp(next);
  }

  function updateSearch(
    patch: Record<string, string | null>,
    submit = !showFilters,
  ) {
    const next = new URLSearchParams(filters);
    for (const [k, v] of Object.entries(patch)) {
      if (!v) next.delete(k);
      else next.set(k, v);
    }
    if ("from" in patch || "to" in patch) setYearError("");
    if (submit) apply(next);
    else setDraft(next);
  }

  function submitQuery(e: FormEvent) {
    e.preventDefault();
    apply(new URLSearchParams(filters), !draftQ.trim());
  }

  function resetAllFilters() {
    updateSearch({
      format: null,
      language: null,
      order: null,
      exact: null,
      from: null,
      to: null,
      count: null,
    });
  }

  async function saveDefaults() {
    if (ui.getState().writingPreferences) return;
    const err = validateYearRange(fromYear, toYear, t);
    setYearError(err);
    if (err) return;
    ui.setState({ writingPreferences: true });
    try {
      // Pin the current results before new defaults can change an inherited search.
      if (!sp.has("custom")) {
        const next = new URLSearchParams(applied);
        next.set("custom", "1");
        setSp(next, { replace: true });
      }
      await api(
        "settings",
        {
          Options: {
            ...(client.getQueryData<Settings>(["settings"]) ?? s).options,
            Format: formats.join(","),
            Language: languages.join(","),
            Order: order,
            Exact: exact,
            FromYear: Number(fromYear),
            ToYear: Number(toYear),
            PageSize: count,
          },
        },
        "PUT",
      );
      await client.invalidateQueries({ queryKey: ["settings"] });
      toast(t("Search defaults saved", "已保存默认搜索筛选"));
    } catch (e) {
      handle(e);
    } finally {
      ui.setState({ writingPreferences: false });
    }
  }

  const query = useAPI<Feed>(
    `books/search?${apiParams}&page=${page}`,
    q.length > 0,
  );
  const favIDs = useFavoriteIDs(s.signedIn);
  const data = query.data;

  // Keyboard page navigation (← / →) when not typing
  useEffect(() => {
    if (!q || !data) return;
    const totalPages = data.total_pages || 1;
    function onKey(e: KeyboardEvent) {
      const tag = (e.target as HTMLElement | null)?.tagName;
      if (
        e.defaultPrevented ||
        e.altKey ||
        e.metaKey ||
        e.ctrlKey ||
        e.shiftKey ||
        tag === "INPUT" ||
        tag === "TEXTAREA" ||
        tag === "SELECT" ||
        document.querySelector('[role="dialog"]')
      ) {
        return;
      }
      if (e.key === "ArrowLeft" && page > 1) {
        e.preventDefault();
        goToPage(page - 1);
      } else if (e.key === "ArrowRight" && page < totalPages) {
        e.preventDefault();
        goToPage(page + 1);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [q, data, page, sp]);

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
    if (!showFilters) continue;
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
          <div>
            <h1>
              {q
                ? t("Search results", "搜索结果")
                : t("Search books", "搜索图书")}
            </h1>
            {q && data && (
              <div role="status" className="page-sub tabular wrap-anywhere">
                {pending &&
                  t(
                    `Showing “${q}” · Changes pending · `,
                    `当前结果为“${q}” · 更改尚未应用 · `,
                  )}
                {t(
                  `Page ${page} of ${data.total_pages || 1} · ${data.books.length} ${data.books.length === 1 ? "book" : "books"}`,
                  `第 ${page} / ${data.total_pages || 1} 页 · 当前 ${data.books.length} 本`,
                )}
              </div>
            )}
          </div>
        </div>
        {q && <ViewSwitch />}
      </div>

      <form className="filter-toolbar search-filters" onSubmit={submitQuery}>
        <div className="filter-toolbar-row">
          <div className="filter-search-box">
            <Search size={15} aria-hidden="true" />
            <input
              type="text"
              name="q"
              autoComplete="off"
              value={draftQ}
              onChange={(e) => updateSearch({ q: e.target.value }, false)}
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
                onClick={() => updateSearch({ q: null })}
              >
                <X size={14} aria-hidden="true" />
              </button>
            )}
          </div>

          <select
            name="order"
            aria-label={t("Sort order", "排序方式")}
            className="sort-order"
            value={order}
            onChange={(e) => updateSearch({ order: e.target.value || null })}
          >
            {SEARCH_SORTS.map(([val, en, cn]) => (
              <option key={val} value={val}>
                {t(en, cn)}
              </option>
            ))}
          </select>

          <Button
            type="button"
            variant={showFilters ? "subtle" : "outline"}
            onClick={() => setShowFilters(!showFilters)}
            aria-expanded={showFilters}
            aria-label={t("Filters", "筛选器")}
            aria-description={t(
              `${activeFilterCount} selected filters`,
              `已选择 ${activeFilterCount} 项筛选`,
            )}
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
          <div
            className="quick-formats"
            role="group"
            aria-label={t("Format", "格式")}
          >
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
            {[...new Set([...QUICK_FORMATS, ...formats])].map((fmt) => {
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
                  {fmt.toUpperCase()}
                </button>
              );
            })}
          </div>
        )}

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
                          format:
                            toggleListValue(formats, fmt).join(",") || null,
                        })
                      }
                    >
                      {fmt.toUpperCase()}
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
                <div className="year-inputs" data-invalid={!!yearError}>
                  <input
                    id="from-year"
                    name="from"
                    autoComplete="off"
                    aria-invalid={!!yearError}
                    aria-describedby={yearError ? "range-error" : undefined}
                    aria-label={t("From year", "起始年份")}
                    type="number"
                    min={1000}
                    max={9999}
                    placeholder={t("From…", "起始年份…")}
                    value={fromYear}
                    onChange={(e) => updateSearch({ from: e.target.value })}
                  />
                  <span className="text-[var(--muted)]">–</span>
                  <input
                    name="to"
                    autoComplete="off"
                    aria-invalid={!!yearError}
                    aria-describedby={yearError ? "range-error" : undefined}
                    aria-label={t("To year", "结束年份")}
                    type="number"
                    min={1000}
                    max={9999}
                    placeholder={t("To…", "结束年份…")}
                    value={toYear}
                    onChange={(e) => updateSearch({ to: e.target.value })}
                  />
                  <button
                    type="button"
                    className="pill-btn"
                    onClick={() => updateSearch({ from: "2020", to: null })}
                  >
                    2020+
                  </button>
                  <button
                    type="button"
                    className="pill-btn"
                    onClick={() => updateSearch({ from: "2010", to: "2019" })}
                  >
                    2010–2019
                  </button>
                </div>
                {yearError && (
                  <p id="range-error" role="alert">
                    {yearError}
                  </p>
                )}
              </div>

              <div className="adv-filter-section">
                <div className="adv-filter-label">
                  {t("Matching & Page size", "匹配模式与每页数量")}
                </div>
                <div className="flex flex-wrap items-center gap-4">
                  <label className="check">
                    <input
                      type="checkbox"
                      checked={exact}
                      onChange={(e) =>
                        updateSearch({
                          exact: e.target.checked ? "true" : null,
                        })
                      }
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
                disabled={writing}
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
        <div className="search-start flex flex-col gap-5">
          <Illustration name="reader" />
          {!recent.length && (
            <div>
              <h2>{t("Looking for a specific edition?", "想找特定版本？")}</h2>
              <p className="mt-2 text-sm">
                {t(
                  "Search by ISBN, or open Filters to choose a language and publication years.",
                  "输入 ISBN 搜索，或打开筛选器指定语言和出版年份。",
                )}
              </p>
            </div>
          )}
          {recent.length > 0 && (
            <div>
              <div className="mb-2 flex items-center justify-between">
                <h2 className="flex items-center gap-2">
                  <Clock size={18} aria-hidden="true" />
                  {t("Recent searches", "最近搜索")}
                </h2>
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
                    onClick={() => updateSearch({ q: term }, true)}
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
        <BooksSkeleton view={view} />
      ) : query.error ? (
        <CollectionError error={query.error} retry={() => query.refetch()} />
      ) : !data?.books.length ? (
        <div className="empty">
          <Illustration name="searching" />
          <p>{t(`No books found for “${q}”.`, `未找到与“${q}”匹配的图书。`)}</p>
          {(chips.length > 0 || formats.length > 0) && (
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
                onClick={() => goToPage(page - 1)}
              >
                <ChevronLeft size={16} aria-hidden="true" />
                {t("Previous", "上一页")}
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
                onClick={() => goToPage(page + 1)}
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
                    goToPage(n);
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
