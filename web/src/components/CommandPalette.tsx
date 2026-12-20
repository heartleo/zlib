import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import * as Dialog from "@radix-ui/react-dialog";
import {
  Activity,
  ChartNoAxesCombined,
  ArrowRight,
  Compass,
  Flame,
  FolderOpen,
  Heart,
  History,
  Palette,
  Rss,
  Search,
  Settings2,
  Sparkles,
  Terminal,
} from "lucide-react";
import {
  pushRecentSearch,
  readRecentSearches,
  ui,
  useT,
  type Settings,
} from "../api";
import { QUICK_FORMATS, searchParams } from "../lib/catalog";

type PaletteItem = {
  id: string;
  label: string;
  description: string;
  hint?: string;
  aliases?: string[];
  icon: typeof Search;
  run: () => void;
};

export function CommandPalette({
  defaults,
  connected,
}: {
  connected: boolean;
  defaults: Settings["options"];
}) {
  const opener = useRef<HTMLElement | null>(null);
  const open = ui((s) => s.paletteOpen);

  const t = useT();
  const nav = useNavigate();
  const [raw, setRaw] = useState("");
  const [active, setActive] = useState(0);
  const [format, setFormat] = useState("");
  const [recent, setRecent] = useState<string[]>([]);

  useEffect(() => {
    if (open) {
      setRaw("");
      setActive(0);
      setFormat("");
      setRecent(readRecentSearches());
    }
  }, [open]);

  function close() {
    ui.setState({ paletteOpen: false });
  }

  function goSearch(q: string, fmt = format) {
    const clean = q.trim();
    if (!clean) {
      close();
      nav("/search");
      return;
    }
    pushRecentSearch(clean);
    const params = fmt ? searchParams("", defaults) : new URLSearchParams();
    params.set("q", clean);
    if (fmt) params.set("format", fmt);
    close();
    nav("/search?" + params.toString());
  }

  const commands: PaletteItem[] = useMemo(
    () => [
      {
        id: "/search",
        label: "/search",
        description: t(
          "Open advanced multi-filter book search",
          "打开多条件高级图书搜索",
        ),
        icon: Search,
        run: () => {
          close();
          nav("/search");
        },
      },
      {
        id: "/discover",
        label: "/discover",
        description: t("Discover books", "发现图书"),
        icon: Compass,
        run: () => {
          close();
          nav("/");
        },
      },
      {
        id: "/popular",
        label: "/popular",
        description: t("Most popular books", "热门图书"),
        icon: Flame,
        run: () => {
          close();
          nav("/popular");
        },
      },
      {
        id: "/recommended",
        label: "/recommended",
        description: t("Picked for you", "为你推荐"),
        icon: Sparkles,
        run: () => {
          close();
          nav("/recommended");
        },
      },
      {
        id: "/dashboard",
        label: "/dashboard",
        description: t(
          "Download and favorite statistics",
          "仪表盘 · 下载与收藏统计",
        ),
        icon: ChartNoAxesCombined,
        run: () => {
          close();
          nav("/dashboard");
        },
      },
      {
        id: "/favorites",
        label: "/favorites",
        description: t("Saved favorite books", "收藏图书"),
        icon: Heart,
        run: () => {
          close();
          nav("/favorites");
        },
      },
      {
        id: "/history",
        label: "/history",
        description: t("Download history", "下载历史"),
        icon: History,
        run: () => {
          close();
          nav("/history");
        },
      },
      {
        id: "/files",
        label: "/files",
        description: t("Server library files", "服务器已保存图书"),
        icon: FolderOpen,
        run: () => {
          close();
          nav("/files");
        },
      },
      {
        id: "/doctor",
        label: "/doctor",
        description: t("Probe trusted Z-Library mirrors", "诊断可用镜像"),
        icon: Activity,
        run: () => {
          close();
          nav("/doctor");
        },
      },
      {
        id: "/opds",
        label: "/opds",
        description: t("OPDS 1.2 reader catalog settings", "OPDS 书库设置"),
        icon: Rss,
        run: () => {
          close();
          nav("/settings/opds");
        },
      },
      {
        id: "/settings",
        label: "/settings",
        aliases: ["/config", "/配置", "/设置", "/profile"],
        description: t(
          "Settings · Account, appearance & delivery",
          "设置 · 账号、外观与发送",
        ),
        icon: Settings2,
        run: () => {
          close();
          nav("/settings/account");
        },
      },
      {
        id: "/theme",
        label: "/theme",
        description: t("Appearance settings", "外观设置"),
        icon: Palette,
        run: () => {
          close();
          nav("/settings/appearance");
        },
      },
    ],
    [nav, t],
  );

  const items: PaletteItem[] = useMemo(() => {
    const q = raw.trim();
    const available = connected
      ? commands
      : commands.filter((c) =>
          ["/settings", "/theme", "/files", "/doctor", "/opds"].includes(c.id),
        );
    if (q.startsWith("/") || !connected) {
      const exact = available.find(
        (c) => c.id === q.toLowerCase() || c.aliases?.includes(q.toLowerCase()),
      );
      if (exact) return [exact];
      const needle = q.replace(/^\//, "").toLowerCase();
      return available.filter(
        (c) =>
          c.label.includes(needle) ||
          c.aliases?.some((a) => a.includes(needle)) ||
          c.description.toLowerCase().includes(needle),
      );
    }
    if (q) {
      const searchItem: PaletteItem = {
        id: "search-query",
        label: t(`Search for “${q}”`, `搜索“${q}”`),
        description: format
          ? t(
              `Format: ${format.toUpperCase()}`,
              `格式：${format.toUpperCase()}`,
            )
          : t("Search title, author, or ISBN", "按书名、作者或 ISBN 搜索"),
        hint: "Enter",
        icon: Search,
        run: () => goSearch(q, format),
      };
      const matchedCmds = commands.filter(
        (c) =>
          c.label.includes(q.toLowerCase()) ||
          c.aliases?.some((a) => a.includes(q.toLowerCase())) ||
          c.description.toLowerCase().includes(q.toLowerCase()),
      );
      return [searchItem, ...matchedCmds.slice(0, 4)];
    }
    const recentItems: PaletteItem[] = recent.map((term) => ({
      id: "recent-" + term,
      label: term,
      description: t("Recent search", "最近搜索"),
      icon: History,
      run: () => goSearch(term, format),
    }));
    return [...recentItems, ...commands];
  }, [raw, format, recent, commands, defaults, t, connected]);

  useEffect(() => {
    setActive(0);
  }, [raw]);

  useEffect(() => {
    if (open)
      document
        .querySelector(".palette-item[data-active=true]")
        ?.scrollIntoView({ block: "nearest" });
  }, [open, active]);
  if (!open) return null;

  return (
    <Dialog.Root open onOpenChange={(v) => !v && close()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content
          className="palette-dialog"
          onOpenAutoFocus={() => {
            opener.current =
              document.activeElement instanceof HTMLElement
                ? document.activeElement
                : null;
          }}
          onCloseAutoFocus={(e) => {
            e.preventDefault();
            if (
              document.activeElement === document.body &&
              opener.current?.isConnected
            )
              opener.current.focus();
          }}
          aria-describedby={undefined}
          onKeyDown={(e) => {
            if (
              e.nativeEvent.isComposing ||
              !(e.target instanceof HTMLInputElement)
            )
              return;
            if (e.key === "ArrowDown") {
              e.preventDefault();
              setActive((i) => (items.length ? (i + 1) % items.length : 0));
            } else if (e.key === "ArrowUp") {
              e.preventDefault();
              setActive((i) =>
                items.length ? (i - 1 + items.length) % items.length : 0,
              );
            } else if (e.key === "Enter" && items[active]) {
              e.preventDefault();
              items[active].run();
            }
          }}
        >
          <Dialog.Title className="sr-only">
            {t("Command palette", "命令与搜索面板")}
          </Dialog.Title>
          <div className="palette-head">
            {raw.trim().startsWith("/") ? (
              <Terminal
                size={18}
                className="text-[var(--accent-text)]"
                aria-hidden="true"
              />
            ) : (
              <Search
                size={18}
                className="text-[var(--muted)]"
                aria-hidden="true"
              />
            )}
            <input
              role="combobox"
              aria-expanded="true"
              aria-controls="command-results"
              aria-activedescendant={
                items[active] ? "cmd-" + active : undefined
              }
              name="command"
              autoComplete="off"
              type="text"
              value={raw}
              onChange={(e) => setRaw(e.target.value)}
              placeholder={
                !connected
                  ? t("Find a command…", "查找命令…")
                  : t(
                      "Search title, author, ISBN, or type / for commands…",
                      "搜索书名、作者、ISBN，或输入 / 查看命令…",
                    )
              }
              aria-label={t("Search or command input", "搜索或命令输入")}
            />
          </div>

          {connected && !raw.trim().startsWith("/") && (
            <div className="flex flex-wrap items-center gap-1.5 border-b border-[var(--line)] px-4 py-2">
              <span className="mr-1 text-[11px] font-semibold uppercase tracking-wider text-[var(--muted-soft)]">
                {t("Format", "格式")}
              </span>
              <button
                type="button"
                className="fmt-filter-pill"
                aria-pressed={format === ""}
                onClick={() => setFormat("")}
              >
                {defaults.Format ? t("Default", "默认") : t("All", "全部")}
              </button>
              {QUICK_FORMATS.slice(0, 5).map((f) => (
                <button
                  key={f}
                  type="button"
                  translate="no"
                  className="fmt-filter-pill"
                  aria-pressed={format === f}
                  onClick={() => setFormat(format === f ? "" : f)}
                >
                  {f.toUpperCase()}
                </button>
              ))}
            </div>
          )}

          <div
            className="palette-list"
            role="listbox"
            aria-label={t("Results", "搜索结果")}
            id="command-results"
          >
            {items.length === 0 ? (
              <div className="px-3 py-6 text-center text-sm text-[var(--muted)]">
                {t("No matching commands", "未找到匹配的命令")}
              </div>
            ) : (
              items.map((item, idx) => {
                const Icon = item.icon;
                return (
                  <button
                    key={item.id}
                    type="button"
                    id={"cmd-" + idx}
                    role="option"
                    tabIndex={-1}
                    aria-selected={idx === active}
                    data-active={idx === active}
                    className="palette-item"
                    onMouseEnter={() => setActive(idx)}
                    onClick={item.run}
                  >
                    <span className="flex min-w-0 items-center gap-2.5">
                      <Icon size={16} aria-hidden="true" />
                      <span className="truncate font-medium">{item.label}</span>
                      <span className="truncate text-xs text-[var(--muted)]">
                        {item.description}
                      </span>
                    </span>
                    <span className="flex items-center gap-1.5 text-xs text-[var(--muted-soft)]">
                      {item.hint && <span>{item.hint}</span>}
                      <ArrowRight size={13} aria-hidden="true" />
                    </span>
                  </button>
                );
              })
            )}
          </div>

          <div className="palette-foot">
            <span>
              {t(
                "↑/↓ navigate · Enter open · / commands",
                "↑/↓ 选择 · Enter 确认 · / 命令模式",
              )}
            </span>
            <span>Esc {t("close", "关闭")}</span>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
