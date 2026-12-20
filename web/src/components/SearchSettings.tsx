import { useState } from "react";
import { ChevronDown } from "lucide-react";
import { useT, type Options } from "../api";
import {
  languageLabel,
  PAGE_SIZES,
  parseCsvList,
  SEARCH_FORMATS,
  SEARCH_LANGUAGES,
  SEARCH_SORTS,
  toggleListValue,
} from "../lib/catalog";

function FilterChoices({
  title,
  all,
  choices,
  label,
  value,
  onChange,
}: {
  title: string;
  all: string;
  choices: readonly string[];
  label: (code: string) => string;
  value: string;
  onChange: (value: string) => void;
}) {
  const t = useT();
  const selected = parseCsvList(value);
  // Keep saved values outside the catalog available for undo until the editor resets.
  const [items] = useState(() => [...new Set([...choices, ...selected])]);
  const summary =
    selected.length > 2
      ? t(`${selected.length} selected`, `已选 ${selected.length} 项`)
      : selected.map(label).join(t(", ", "、")) || t("Any", "不限");

  return (
    <details className="group min-w-0">
      <summary className="setting-multiple">
        <span>{title}</span>
        <span className="setting-multiple-value">
          <span>{summary}</span>
          <ChevronDown
            size={16}
            aria-hidden="true"
            className="shrink-0 text-muted-foreground group-open:rotate-180"
          />
        </span>
      </summary>
      <fieldset
        aria-label={title}
        className="grid min-w-0 grid-cols-[repeat(auto-fit,minmax(min(100%,8rem),1fr))] gap-x-2 border-b border-line py-2"
      >
        <label className="check col-span-full min-h-9">
          <input
            type="checkbox"
            checked={!selected.length}
            disabled={!selected.length}
            onChange={() => onChange("")}
          />
          {all}
        </label>
        {items.map((code) => (
          <label className="check min-h-9" key={code}>
            <input
              type="checkbox"
              className="shrink-0"
              value={code}
              checked={selected.includes(code)}
              onChange={() =>
                onChange(toggleListValue(selected, code).join(","))
              }
            />
            <span
              className="whitespace-normal [overflow-wrap:anywhere]"
              translate="no"
            >
              {label(code)}
            </span>
          </label>
        ))}
      </fieldset>
    </details>
  );
}

const currentYear = new Date().getFullYear();
const years = Array.from(
  { length: currentYear - 1950 + 1 },
  (_, i) => currentYear - i,
);

function YearSelect({
  name,
  value,
  onChange,
  invalid,
}: {
  name: "FromYear" | "ToYear";
  value: number;
  onChange: (value: number) => void;
  invalid: boolean;
}) {
  const t = useT();
  const from = name === "FromYear";
  const [custom, setCustom] = useState(() => !!value && !years.includes(value));
  return (
    <div className="grid min-w-0 content-start gap-2">
      <label>
        {from ? t("From year", "起始年份") : t("To year", "结束年份")}
        <select
          name={name}
          autoComplete="off"
          value={custom ? "custom" : value || ""}
          aria-invalid={invalid}
          aria-describedby={invalid ? "year-error" : undefined}
          onChange={(e) => {
            const next = e.target.value;
            setCustom(next === "custom");
            if (next !== "custom") onChange(Number(next));
          }}
        >
          <option value="">{t("Any", "不限")}</option>
          <option value="custom">{t("Custom", "自定义")}</option>
          {years.map((year) => (
            <option key={year}>{year}</option>
          ))}
        </select>
      </label>
      {custom && (
        <input
          aria-label={
            from
              ? t("Custom from year", "自定义起始年份")
              : t("Custom to year", "自定义结束年份")
          }
          type="number"
          inputMode="numeric"
          required
          min={1000}
          max={9999}
          placeholder="1000–9999"
          value={value || ""}
          onChange={(e) => onChange(Number(e.target.value))}
          aria-invalid={invalid}
          aria-describedby={invalid ? "year-error" : undefined}
        />
      )}
    </div>
  );
}

export function SearchSettings({
  o,
  change,
  yearError,
}: {
  o: Options;
  change: (patch: Partial<Options>) => void;
  yearError: string;
}) {
  const t = useT();
  return (
    <>
      <FilterChoices
        title={t("Default languages", "默认语言")}
        all={t("All languages", "所有语言")}
        choices={SEARCH_LANGUAGES.map(([code]) => code)}
        label={(code) => languageLabel(code, t)}
        value={o.Language}
        onChange={(Language) => change({ Language })}
      />
      <FilterChoices
        title={t("Default formats", "默认格式")}
        all={t("All formats", "所有格式")}
        choices={SEARCH_FORMATS}
        label={(code) => code.toUpperCase()}
        value={o.Format}
        onChange={(Format) => change({ Format })}
      />
      <label>
        {t("Default sort order", "默认排序")}
        <select
          name="Order"
          autoComplete="off"
          value={o.Order}
          onChange={(e) => change({ Order: e.target.value })}
        >
          {SEARCH_SORTS.map(([v, en, cn]) => (
            <option key={v} value={v}>
              {t(en, cn)}
            </option>
          ))}
        </select>
      </label>
      <div className="grid grid-cols-2 gap-3">
        {(["FromYear", "ToYear"] as const).map((name) => (
          <YearSelect
            key={name}
            name={name}
            value={o[name]}
            onChange={(year) => change({ [name]: year })}
            invalid={!!yearError}
          />
        ))}
      </div>
      {yearError && (
        <p role="alert" id="year-error">
          {yearError}
        </p>
      )}
      <label>
        {t("Results per page", "每页数量")}
        <select
          name="PageSize"
          autoComplete="off"
          value={o.PageSize || 24}
          onChange={(e) => change({ PageSize: Number(e.target.value) })}
        >
          {PAGE_SIZES.map((n) => (
            <option key={n}>{n}</option>
          ))}
        </select>
      </label>
      <label className="check">
        <input
          name="Exact"
          type="checkbox"
          checked={o.Exact}
          onChange={(e) => change({ Exact: e.target.checked })}
        />
        {t("Exact match by default", "默认精确匹配")}
      </label>
    </>
  );
}
