import { QueryClient, useQuery } from "@tanstack/react-query";
import { create } from "zustand";

export type Book = {
  id: string;
  name: string;
  authors?: string[];
  cover?: string;
  publisher?: string;
  year?: string;
  language?: string;
  extension?: string;
  size?: string;
  rating?: string;
  quality?: string;
  description?: string;
  categories?: string;
  edition?: string;
  isbn?: string;
  isbn_13?: string;
  isbn_10?: string;
  pages?: string;
  date?: string;
};

export type Feed = {
  partial?: boolean;
  books: Book[];
  total_pages: number;
  page: number;
};

export type Session = {
  setup: boolean;
  authenticated: boolean;
  csrf: string;
  expires: string;
  sessions: number;
};

export type Profile = {
  name: string;
  email: string;
  daily_amount?: number;
  daily_remaining: number;
  daily_allowed: number;
  quota_known: boolean;
  kindle_email?: string;
  premium?: boolean;
  confirmed?: boolean;
  donations_active?: boolean;
  donations_expire?: string;
};

export const palettes = ["teal", "indigo", "amber", "rose"] as const;
export type Palette = (typeof palettes)[number];

export type KindleDevice = {
  id: string;
  name: string;
  email: string;
  default: boolean;
};

export type Options = {
  Domain: string;
  Folder: string;
  Layout: string;
  Language: string;
  Format: string;
  Order: string;
  FromYear: number;
  ToYear: number;
  PageSize: number;
  Theme: string;
  Palette: Palette;
  Locale: string;
  View: string;
  Retries: number;
  Exact: boolean;
  OPDS: boolean;
  User: string;
  Origin: string;
  Kindle: {
    to: string;
    devices?: KindleDevice[];
    from: string;
    smtp_host: string;
    smtp_port: number;
    smtp_security?: string;
  };
};

export type Settings = {
  proxyEnv: boolean;
  proxySource: "environment" | "custom" | "system";
  kindleEnv?: { ready: boolean; security: string } | null;
  maxKindleDevices: number;
  deliveryFormats?: Record<"kindle" | "weread", string[]>;
  options: Options;
  version: string;
  signedIn: boolean;
  weRead: boolean;
  domain: string;
  configured: Record<string, boolean>;
  domains: string[];
  root: string;
};

export type FavoriteIDs = {
  added: string[];
  hidden: string[];
};

export type ServerFile = {
  path: string;
  name: string;
  extension?: string;
  size: number;
  mod_time: string;
};

export type ServerFilesResponse = {
  files: ServerFile[];
  root: string;
};

export const client = new QueryClient({
  defaultOptions: {
    // A loopback or LAN server can still be available when the device is
    // offline. Never queue a delivery to run on a future reconnect.
    queries: {
      retry: false,
      staleTime: 60000,
      refetchOnWindowFocus: false,
      networkMode: "always",
    },
    mutations: { retry: false, networkMode: "always" },
  },
});

function readStorage(key: string, fallback: string) {
  try {
    return localStorage.getItem(key) || fallback;
  } catch {
    return fallback;
  }
}

export function writeStorage(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Ignore storage quota or private mode errors.
  }
}

const RECENT_KEY = "zlib_recent_searches_v1";

export function readRecentSearches(): string[] {
  try {
    const raw = localStorage.getItem(RECENT_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed
      .filter((x): x is string => typeof x === "string" && x.trim().length > 0)
      .slice(0, 8);
  } catch {
    return [];
  }
}

export function pushRecentSearch(query: string): string[] {
  const clean = query.trim();
  if (!clean) return readRecentSearches();
  const next = [
    clean,
    ...readRecentSearches().filter(
      (x) => x.toLowerCase() !== clean.toLowerCase(),
    ),
  ].slice(0, 8);
  writeStorage(RECENT_KEY, JSON.stringify(next));
  return next;
}

export function clearRecentSearches(): string[] {
  writeStorage(RECENT_KEY, "[]");
  return [];
}

const savedPalette = readStorage("palette", "teal");
export const ui = create<{
  locale: string;
  theme: string;
  resume?: { key: string; book: Book };
  previewTheme?: string;
  previewPalette?: Palette;
  writingPreferences: boolean;
  palette: Palette;
  view: string;
  collapsed: boolean;
  drafts: number;
  mobile: boolean;
  paletteOpen: boolean;
  notice: string;
  error: boolean;
}>(() => ({
  locale: readStorage("locale", "auto"),
  theme: readStorage("theme", "system"),
  writingPreferences: false,
  palette: palettes.find((p) => p === savedPalette) ?? "teal",
  view: "grid",
  collapsed: readStorage("zlib_rail", "open") === "closed",
  drafts: 0,
  mobile: false,
  paletteOpen: false,
  notice: "",
  error: false,
}));

let timer: number;
export function toast(notice: string, error = false) {
  ui.setState({ notice, error });
  clearTimeout(timer);
  timer = window.setTimeout(() => ui.setState({ notice: "" }), 4500);
}

export function language(locale: string) {
  return (
    locale === "zh" ||
    (locale === "auto" && navigator.language.startsWith("zh"))
  );
}

export function useT() {
  const zh = language(ui((s) => s.locale));
  return (en: string, cn: string) => (zh ? cn : en);
}

export function msg(code: string) {
  const errors: Record<string, string[]> = {
    invalid_login: [
      "Check your password or setup token.",
      "请检查密码或初始化令牌。",
    ],
    password_length: [
      "Use a password of 12–256 bytes.",
      "密码长度应为 12–256 字节。",
    ],
    unauthorized: ["Sign in again.", "请重新登录。"],
    csrf: ["Refresh this page and try again.", "请刷新页面重试。"],
    invalid_input: ["Check your input and try again.", "请检查输入后重试。"],
    invalid_settings: [
      "Check the domain, folder and delivery settings.",
      "请检查域名、目录及发送配置。",
    ],
    not_found: ["The requested item was not found.", "未找到请求的资源。"],
    save_failed: [
      "Cannot save. Check directory permissions.",
      "保存失败，请检查目录权限。",
    ],
    no_domain: [
      "No reachable mirror. Run diagnostics.",
      "未找到可用镜像，请运行网络诊断。",
    ],
    library_login: [
      "Z-Library login failed. Check the account or mirror.",
      "登录失败，请检查账号或镜像。",
    ],
    login_required: [
      "Reconnect your Z-Library account in Settings.",
      "请在设置中重新登录 Z-Library。",
    ],
    diagnostics_interrupted: [
      "Mirror checks were interrupted. Run the check again.",
      "镜像检测中断，请重新检测。",
    ],
    network: [
      "Check your network connection, then try again.",
      "请检查网络连接后重试。",
    ],
    upstream: [
      "The library did not respond. Check your connection and mirror.",
      "图书服务无响应，请检查网络和镜像。",
    ],
    smtp_password: [
      "Re-enter your SMTP password after changing the server or sender.",
      "更换服务器或发件邮箱后，请重新输入 SMTP 密码。",
    ],
    kindle_managed: [
      "Kindle settings are managed by the server. Refresh the page.",
      "Kindle 配置由服务器管理，请刷新页面。",
    ],
    kindle_settings: ["Configure Kindle delivery first.", "请先配置 Kindle。"],
    kindle_devices: [
      "Check your Kindle devices in Settings and select them again.",
      "请在设置中检查 Kindle 设备并重新选择。",
    ],
    kindle_rejected: [
      "The mail server rejected all selected Kindle addresses.",
      "邮件服务器拒绝了所有选中的 Kindle 邮箱。",
    ],
    weread_settings: ["Connect WeRead first.", "请先授权微信读书。"],
    weread_unconfirmed: [
      "WeRead hasn’t confirmed the import. Check your shelf before retrying. Another attempt may count toward your limit.",
      "微信读书尚未确认导入结果。请先检查书架，重试可能会再次消耗导入额度。",
    ],
    weread_expired: [
      "The WeRead QR code expired. Get a new code and scan it again.",
      "微信读书二维码已过期，请重新获取并扫码。",
    ],
    weread_declined: [
      "You declined the login in WeChat. Get a new QR code to try again.",
      "已在微信中取消授权。如需登录，请重新获取二维码。",
    ],
    weread_login_failed: [
      "Couldn’t sign in to WeRead. Get a new QR code and try again.",
      "微信读书登录失败，请重新获取二维码后重试。",
    ],
    empty_download: [
      "The book was empty. Check the mirror and your quota before retrying.",
      "下载的文件为空，请检查镜像和剩余额度后再试。",
    ],
    download_incomplete: [
      "Download interrupted. Check your connection and remaining quota before retrying.",
      "下载中断，请检查网络和剩余额度后再试。",
    ],
    device_write_failed: [
      "Could not write the file. Check available storage and folder permissions.",
      "无法写入本地文件，请检查存储空间和文件夹权限。",
    ],
    unsupported_format: [
      "This reader does not support the file format.",
      "该阅读器不支持此文件格式。",
    ],
    delivery_failed: [
      "Delivery failed. Check the format and account.",
      "发送失败，请检查格式和账号。",
    ],
    rate_limited: [
      "Too many attempts. Wait one minute.",
      "尝试过于频繁，请稍等一分钟。",
    ],
  };
  return (errors[code] || ["Request failed. Try again.", "请求失败，请重试。"])[
    language(ui.getState().locale) ? 1 : 0
  ];
}

export async function request(
  path: string,
  body?: unknown,
  method = body === undefined ? "GET" : "POST",
  options?: { signal: AbortSignal; accept: string },
) {
  const csrf = client.getQueryData<Session>(["session"])?.csrf || "";
  const r = await fetch("/api/v1/" + path, {
    method,
    signal: options?.signal,
    body: body === undefined ? undefined : JSON.stringify(body),
    headers: {
      ...(options && { Accept: options.accept }),
      "Content-Type": "application/json",
      "X-Zlib-Web": "1",
      "X-CSRF-Token": csrf,
    },
  }).catch(() => {
    throw new Error("network");
  });
  if (!r.ok) {
    const e = await r.json().catch(() => ({ error: "network" }));
    if (e.error === "unauthorized") {
      client.clear();
      location.reload();
    }
    throw new Error(e.error);
  }
  return r;
}

export async function api<T>(
  path: string,
  body?: unknown,
  method?: string,
): Promise<T> {
  return (await request(path, body, method)).json();
}

export function useAPI<T>(path: string, enabled = true) {
  return useQuery({ queryKey: [path], queryFn: () => api<T>(path), enabled });
}

export function useFavoriteIDs(enabled = true) {
  return useAPI<FavoriteIDs>("favorites/ids", enabled);
}

export function isBookFavorited(
  bookId: string,
  favIDs?: FavoriteIDs,
  inFavoritesFeed = false,
): boolean {
  if (!bookId) return false;
  if (favIDs?.added?.includes(bookId)) return true;
  if (favIDs?.hidden?.includes(bookId)) return false;
  return inFavoritesFeed;
}

export function refresh() {
  return client.invalidateQueries();
}

export function handle(e: unknown) {
  toast(msg((e as Error).message), true);
}
