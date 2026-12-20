import type { Settings } from "../api";

// A shared or explicitly reset search must not inherit the viewer's defaults.
export function searchParams(raw: string, defaults: Settings["options"]) {
  const params = new URLSearchParams(raw);
  const filters = {
    format: defaults.Format,
    language: defaults.Language,
    order: defaults.Order,
    exact: defaults.Exact,
    from: defaults.FromYear,
    to: defaults.ToYear,
    count: defaults.PageSize === 24 ? 0 : defaults.PageSize,
  };
  if (
    !params.has("custom") &&
    !Object.keys(filters).some((k) => params.has(k))
  ) {
    for (const [key, value] of Object.entries(filters)) {
      if (value) params.set(key, String(value));
    }
  }
  return params;
}

export const SEARCH_FORMATS = [
  "epub",
  "pdf",
  "mobi",
  "azw3",
  "azw",
  "fb2",
  "djvu",
  "djv",
  "rtf",
  "txt",
  "lit",
] as const;

export const QUICK_FORMATS = [
  "epub",
  "pdf",
  "mobi",
  "azw3",
  "fb2",
  "djvu",
  "txt",
] as const;

export const SEARCH_LANGUAGES = [
  ["english", "English", "英语"],
  ["chinese", "Chinese", "中文"],
  ["russian", "Russian", "俄语"],
  ["french", "French", "法语"],
  ["german", "German", "德语"],
  ["spanish", "Spanish", "西班牙语"],
  ["japanese", "Japanese", "日语"],
  ["korean", "Korean", "韩语"],
  ["italian", "Italian", "意大利语"],
  ["portuguese", "Portuguese", "葡萄牙语"],
  ["arabic", "Arabic", "阿拉伯语"],
  ["dutch", "Dutch", "荷兰语"],
  ["polish", "Polish", "波兰语"],
  ["turkish", "Turkish", "土耳其语"],
  ["hindi", "Hindi", "印地语"],
] as const;

export const SEARCH_SORTS = [
  ["", "Default order", "默认排序"],
  ["popular", "Popular", "热门优先"],
  ["bestmatch", "Best match", "最佳匹配"],
  ["date", "Recently added", "最近添加"],
  ["titleA", "Title A–Z", "书名升序"],
  ["title", "Title Z–A", "书名降序"],
  ["year", "Year", "出版年份"],
  ["filesize", "Largest file", "文件最大"],
  ["filesizeA", "Smallest file", "文件最小"],
] as const;

export const PAGE_SIZES = [18, 24, 36, 50] as const;

export function formatBadgeClass(ext?: string): string {
  const clean = (ext || "").trim().toLowerCase();
  switch (clean) {
    case "epub":
      return "fmt-epub";
    case "pdf":
      return "fmt-pdf";
    case "mobi":
      return "fmt-mobi";
    case "azw3":
      return "fmt-azw3";
    case "azw":
      return "fmt-azw";
    case "fb2":
      return "fmt-fb2";
    case "djvu":
      return "fmt-djvu";
    case "djv":
      return "fmt-djv";
    case "txt":
      return "fmt-txt";
    case "rtf":
      return "fmt-rtf";
    case "lit":
      return "fmt-lit";
    default:
      return "fmt-default";
  }
}

export function parseCsvList(raw: string): string[] {
  const out: string[] = [];
  const seen = new Set<string>();
  for (const part of raw.split(",")) {
    const clean = part.trim().toLowerCase();
    if (!clean || seen.has(clean)) continue;
    seen.add(clean);
    out.push(clean);
  }
  return out;
}

export function toggleListValue(list: string[], value: string): string[] {
  const clean = value.trim().toLowerCase();
  if (!clean) return list;
  return list.includes(clean)
    ? list.filter((item) => item !== clean)
    : [...list, clean];
}

export function languageLabel(
  code: string,
  t: (en: string, cn: string) => string,
): string {
  const found = SEARCH_LANGUAGES.find(
    ([id]) => id === code.trim().toLowerCase(),
  );
  if (found) return t(found[1], found[2]);
  return code ? code[0].toUpperCase() + code.slice(1) : "";
}

export function sortLabel(
  order: string,
  t: (en: string, cn: string) => string,
): string {
  const found = SEARCH_SORTS.find(([id]) => id === order);
  return found ? t(found[1], found[2]) : order;
}

export function validateYearRange(
  fromRaw: string,
  toRaw: string,
  t: (en: string, cn: string) => string,
): string {
  const f = fromRaw.trim();
  const to = toRaw.trim();
  const validYear = (s: string) => {
    if (!s) return 0;
    if (!/^\d{4}$/.test(s)) return -1;
    const n = Number(s);
    return n >= 1000 && n <= 9999 ? n : -1;
  };
  const fv = validYear(f);
  if (fv < 0) {
    return t(
      "From year must be a 4-digit year (1000–9999).",
      "起始年份必须为 4 位数字（1000–9999）。",
    );
  }
  const tv = validYear(to);
  if (tv < 0) {
    return t(
      "To year must be a 4-digit year (1000–9999).",
      "结束年份必须为 4 位数字（1000–9999）。",
    );
  }
  if (fv > 0 && tv > 0 && fv > tv) {
    return t(
      "From year must be less than or equal to To year.",
      "起始年份不能大于结束年份。",
    );
  }
  return "";
}

export function formatBytes(bytes: number, zh: boolean): string {
  const locale = zh ? "zh-CN" : "en-US";
  if (bytes < 1024) {
    return `${new Intl.NumberFormat(locale).format(bytes)}\u00a0B`;
  }
  const units = ["KB", "MB", "GB"];
  let value = bytes / 1024;
  let idx = 0;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx++;
  }
  return `${new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(value)}\u00a0${units[idx]}`;
}

export function formatDate(raw: string, zh: boolean): string {
  if (!raw) return "";
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return new Intl.DateTimeFormat(zh ? "zh-CN" : "en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  }).format(d);
}

const ENTITY_MAP: Record<string, string> = {
  "&nbsp;": " ",
  "&amp;": "&",
  "&lt;": "<",
  "&gt;": ">",
  "&quot;": '"',
  "&#39;": "'",
  "&apos;": "'",
  "&ldquo;": "“",
  "&rdquo;": "”",
  "&lsquo;": "‘",
  "&rsquo;": "’",
  "&mdash;": "—",
  "&ndash;": "–",
  "&hellip;": "…",
  "&middot;": "·",
};

function decodeEntities(text: string): string {
  return text
    .replace(
      /&(?:nbsp|amp|lt|gt|quot|apos|#39|ldquo|rdquo|lsquo|rsquo|mdash|ndash|hellip|middot);/gi,
      (m) => ENTITY_MAP[m.toLowerCase()] || m,
    )
    .replace(/&#(\d+);/g, (_, num) => {
      const code = Number(num);
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff
        ? String.fromCodePoint(code)
        : "";
    })
    .replace(/&#x([0-9a-f]+);/gi, (_, hex) => {
      const code = parseInt(hex, 16);
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff
        ? String.fromCodePoint(code)
        : "";
    });
}

function synopsisTagEnd(raw: string, start: number): number {
  if (raw.startsWith("<!--", start)) {
    const end = raw.indexOf("-->", start + 4);
    return end < 0 ? -1 : end + 2;
  }
  for (let i = start + 1; i < raw.length; i++) {
    const char = raw[i];
    if (char === ">") return i;
    if (char === '"' || char === "'") {
      i = raw.indexOf(char, i + 1);
      if (i < 0) return -1;
    }
  }
  return -1;
}

// Extract React text only. Decode each fragment before joining so inline
// markup cannot join two halves of an entity.
export function formatSynopsis(raw?: string): string[] {
  if (!raw) return [];
  const tag = /<\/?([a-z][\w:.-]*|!)/gi;
  const block = /^(?:br|p|div|li|blockquote|h[1-6])$/i;
  const parts: string[] = [];
  let start = 0;
  let match;
  while ((match = tag.exec(raw))) {
    const end = synopsisTagEnd(raw, match.index);
    if (end < 0) break;
    parts.push(decodeEntities(raw.slice(start, match.index)));
    if (block.test(match[1])) parts.push("\n");
    start = end + 1;
    tag.lastIndex = start;
  }
  parts.push(decodeEntities(raw.slice(start)));
  return parts
    .join("")
    .split(/[\r\n]+/)
    .map((line) => line.replace(/[ \t\u00a0]+/g, " ").trim())
    .filter(Boolean);
}
