import { useRef } from "react";
import { Skeleton } from "./ui/skeleton";
import { Search, X } from "lucide-react";
import { useT } from "../api";

export function CollectionFilter({
  label,
  placeholder,
  query,
  setQuery,
  format,
  setFormat,
  counts,
  total,
  loading,
}: {
  label: string;
  placeholder: string;
  query: string;
  setQuery: (value: string) => void;
  format: string;
  setFormat: (value: string) => void;
  counts: [string, number][];
  total: number;
  loading?: boolean;
}) {
  const t = useT();
  const input = useRef<HTMLInputElement>(null);
  return (
    <div className="collection-filter">
      <div className="filter-search-box">
        <Search size={17} aria-hidden="true" />
        <input
          ref={input}
          type="text"
          autoComplete="off"
          name="filter"
          aria-label={label}
          placeholder={placeholder}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape" && !e.nativeEvent.isComposing) setQuery("");
          }}
        />
        {query && (
          <button
            type="button"
            className="clear-input-btn"
            aria-label={t("Clear filter", "清空筛选")}
            onClick={() => {
              setQuery("");
              input.current?.focus();
            }}
          >
            <X size={16} aria-hidden="true" />
          </button>
        )}
      </div>
      {loading ? (
        <Skeleton className="filter-placeholder" />
      ) : (
        (counts.length > 0 || format) && (
          <select
            name="format"
            aria-label={t("Filter by format", "按格式筛选")}
            value={format}
            onChange={(e) => setFormat(e.target.value)}
          >
            <option value="">
              {t("All formats", "全部格式")} ({total})
            </option>
            {format && !counts.some(([ext]) => ext === format) && (
              <option value={format}>{format} (0)</option>
            )}
            {counts.map(([ext, n]) => (
              <option translate="no" key={ext} value={ext}>
                {ext} ({n})
              </option>
            ))}
          </select>
        )
      )}
    </div>
  );
}
