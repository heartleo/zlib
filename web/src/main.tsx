import { useEffect, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  BrowserRouter,
  Link,
  NavLink,
  Navigate,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import {
  Activity,
  AlertCircle,
  ArrowRight,
  BookOpen,
  CheckCircle2,
  Compass,
  Eye,
  EyeOff,
  Flame,
  FolderOpen,
  Globe2,
  Heart,
  History,
  LoaderCircle,
  LogOut,
  Menu,
  Monitor,
  Moon,
  PanelLeft,
  Rss,
  Search,
  Settings2,
  Sparkles,
  Sun,
  UserRound,
} from "lucide-react";
import {
  api,
  client,
  handle,
  language,
  msg,
  pushRecentSearch,
  ui,
  useAPI,
  useT,
  writeStorage,
  type Profile,
  type Session,
  type Settings,
} from "./api";
import { Artwork } from "./components/Artwork";
import { CommandPalette } from "./components/CommandPalette";
import { Button } from "./components/ui/button";
import { Dashboard } from "./pages/Dashboard";
import { FeedPage } from "./pages/FeedPage";
import { FilesPage } from "./pages/FilesPage";
import { Account, Doctor, Preferences } from "./pages/Preferences";
import { SearchPage } from "./pages/SearchPage";
import "./style.css";

function Brand() {
  return (
    <div className="brand" translate="no">
      <span>
        <BookOpen size={20} strokeWidth={2.2} aria-hidden="true" />
      </span>
      <strong>zlib</strong>
    </div>
  );
}

function Theme() {
  const { locale, theme } = ui();
  const t = useT();
  const Icon = theme === "light" ? Sun : theme === "dark" ? Moon : Monitor;
  return (
    <div className="flex items-center gap-1">
      <Button
        variant="ghost"
        size="sm"
        onClick={() => ui.setState({ locale: language(locale) ? "en" : "zh" })}
      >
        <Globe2 size={16} aria-hidden="true" />
        {t("中文", "EN")}
      </Button>
      <Button
        variant="ghost"
        size="icon"
        aria-label={t("Change theme", "切换主题")}
        title={theme}
        onClick={() =>
          ui.setState({
            theme:
              theme === "light"
                ? "dark"
                : theme === "dark"
                  ? "system"
                  : "light",
          })
        }
      >
        <Icon size={17} aria-hidden="true" />
      </Button>
    </div>
  );
}

function SignIn({ setup }: { setup: boolean }) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [show, setShow] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api("session", Object.fromEntries(new FormData(e.currentTarget)));
      await client.invalidateQueries({ queryKey: ["session"] });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="gate">
      <div className="gate-card">
        <aside>
          <Artwork />
          <Brand />
        </aside>
        <section>
          <header>
            <Brand />
            <Theme />
          </header>
          <form onSubmit={submit}>
            <h1>
              {setup
                ? t("Set up your library", "初始化书库")
                : t("Welcome back", "欢迎回来")}
            </h1>
            <p>
              {setup
                ? t(
                    "Create an admin password for this server. You’ll connect Z-Library next.",
                    "设置此服务器的管理密码，下一步连接 Z-Library。",
                  )
                : t(
                    "Sign in with your server admin password.",
                    "使用服务器管理密码登录。",
                  )}
            </p>
            {setup && (
              <label>
                {t("Setup token", "初始化令牌")}
                <input
                  name="Token"
                  autoFocus
                  required
                  spellCheck={false}
                  autoComplete="off"
                  placeholder={t(
                    "Paste your one-time token…",
                    "粘贴一次性令牌…",
                  )}
                />
                <small>
                  {t(
                    "Find it in the terminal or container logs.",
                    "在启动终端或容器日志中查看。",
                  )}
                </small>
              </label>
            )}
            <label>
              {t("Admin password", "管理密码")}
              <div className="relative">
                <input
                  name="Password"
                  type={show ? "text" : "password"}
                  autoFocus={!setup}
                  required
                  minLength={setup ? 12 : 1}
                  autoComplete={setup ? "new-password" : "current-password"}
                  placeholder={
                    setup
                      ? t("At least 12 characters…", "至少 12 个字符…")
                      : t("Enter password…", "输入密码…")
                  }
                />
                <button
                  className="peek"
                  type="button"
                  aria-label={t("Show or hide password", "显示或隐藏密码")}
                  onClick={() => setShow(!show)}
                >
                  {show ? (
                    <EyeOff size={17} aria-hidden="true" />
                  ) : (
                    <Eye size={17} aria-hidden="true" />
                  )}
                </button>
              </div>
            </label>
            {error && <p role="alert">{msg(error)}</p>}
            <Button disabled={busy}>
              {busy ? (
                <LoaderCircle className="animate-spin" aria-hidden="true" />
              ) : setup ? (
                t("Continue", "继续")
              ) : (
                t("Sign in", "登录")
              )}
              <ArrowRight size={17} aria-hidden="true" />
            </Button>
          </form>
        </section>
      </div>
    </div>
  );
}

function Library({ s }: { s: Settings }) {
  const t = useT();
  const nav = useNavigate();
  const loc = useLocation();
  const { collapsed, mobile } = ui();
  const profile = useAPI<Profile>("profile", s.signedIn);
  const p = profile.data;
  const [q, setQ] = useState("");

  useEffect(() => {
    ui.setState({ mobile: false });
    setQ(new URLSearchParams(loc.search).get("q") || "");
  }, [loc]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        ui.setState({ paletteOpen: !ui.getState().paletteOpen });
        return;
      }
      if (e.key === "/") {
        const tag = (e.target as HTMLElement | null)?.tagName;
        if (
          tag === "INPUT" ||
          tag === "TEXTAREA" ||
          tag === "SELECT" ||
          document.querySelector('[role="dialog"]')
        ) {
          return;
        }
        e.preventDefault();
        ui.setState({ paletteOpen: true });
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const groups = [
    {
      title: t("Browse", "浏览"),
      items: [
        ["/", Compass, t("Discover", "发现")],
        ["/search", Search, t("Search", "高级搜索")],
        ["/popular", Flame, t("Popular", "热门图书")],
        ["/recommended", Sparkles, t("For you", "为你推荐")],
      ] as const,
    },
    {
      title: t("Library", "书库"),
      items: [
        ["/favorites", Heart, t("Favorites", "收藏")],
        ["/history", History, t("Downloads", "下载历史")],
        ["/files", FolderOpen, t("Server files", "服务器文件")],
      ] as const,
    },
    {
      title: t("System", "系统"),
      items: [
        ["/settings/opds", Rss, "OPDS"],
        ["/doctor", Activity, t("Diagnostics", "网络诊断")],
        ["/settings/account", Settings2, t("Settings", "设置")],
      ] as const,
    },
  ];

  async function logout() {
    await api("session/logout", {});
    client.clear();
    location.assign("/");
  }

  const quotaPct = p?.quota_known
    ? Math.min(
        100,
        Math.max(
          0,
          Math.round((p.daily_remaining / Math.max(1, p.daily_allowed)) * 100),
        ),
      )
    : 0;

  return (
    <div
      className={
        "shell " + (collapsed ? "compact " : "") + (mobile ? "mobile" : "")
      }
    >
      <a className="skip-link" href="#main-content">
        {t("Skip to content", "跳到正文")}
      </a>
      <div className="shell-aurora" aria-hidden="true" />
      {mobile && (
        <button
          type="button"
          className="scrim rail-scrim"
          aria-label={t("Close navigation", "关闭导航")}
          onClick={() => ui.setState({ mobile: false })}
        />
      )}

      <aside className="rail">
        <div className="rail-top">
          <Brand />
        </div>

        <button
          type="button"
          className="rail-search-btn"
          aria-label={t("Open quick search and commands", "打开快速搜索与命令")}
          onClick={() => ui.setState({ paletteOpen: true })}
        >
          <span className="flex items-center gap-2">
            <Search size={15} aria-hidden="true" />
            <span>{t("Quick search", "快速搜索")}</span>
          </span>
          <span className="kbd" translate="no">
            ⌘K
          </span>
        </button>

        {groups.map((group) => (
          <div className="rail-group" key={group.title}>
            <div className="rail-group-label">{group.title}</div>
            <nav aria-label={group.title}>
              {group.items.map(([path, Icon, label]) => (
                <NavLink key={path} title={label} to={path} end={path === "/"}>
                  <Icon size={17} aria-hidden="true" />
                  <span>{label}</span>
                </NavLink>
              ))}
            </nav>
          </div>
        ))}

        <Link className="account" to="/settings/account">
          <div className="avatar">
            <UserRound size={17} aria-hidden="true" />
          </div>
          <div className="account-meta">
            <span>{p?.name || p?.email || t("My account", "我的账号")}</span>
            <small className="tabular">
              {p?.quota_known
                ? t(
                    `${p.daily_remaining} of ${p.daily_allowed} left today`,
                    `今日剩余 ${p.daily_remaining} / ${p.daily_allowed}`,
                  )
                : s.signedIn
                  ? "Z-Library"
                  : t("Connect Z-Library", "连接 Z-Library")}
            </small>
            {p?.quota_known && (
              <div className="quota-mini" aria-hidden="true">
                <span style={{ width: `${quotaPct}%` }} />
              </div>
            )}
          </div>
        </Link>
      </aside>

      <main>
        <header className="toolbar">
          <Button
            className="desktop"
            size="icon"
            variant="ghost"
            aria-label={t("Toggle sidebar", "切换侧栏")}
            onClick={() => ui.setState({ collapsed: !collapsed })}
          >
            <PanelLeft size={18} aria-hidden="true" />
          </Button>
          <Button
            className="phone"
            size="icon"
            variant="ghost"
            aria-label={t("Menu", "菜单")}
            onClick={() => ui.setState({ mobile: true })}
          >
            <Menu size={19} aria-hidden="true" />
          </Button>

          <form
            className="search"
            role="search"
            onSubmit={(e) => {
              e.preventDefault();
              const clean = q.trim();
              if (clean) {
                pushRecentSearch(clean);
                nav("/search?q=" + encodeURIComponent(clean));
              } else {
                nav("/search");
              }
            }}
          >
            <Search size={16} aria-hidden="true" />
            <input
              type="search"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={t(
                "Search title, author or ISBN…",
                "搜索书名、作者或 ISBN…",
              )}
              aria-label={t("Search", "搜索")}
            />
            <span className="toolbar-kbd" translate="no">
              /
            </span>
          </form>

          <Theme />
          <Button
            size="icon"
            variant="ghost"
            aria-label={t("Sign out", "退出管理端")}
            title={t("Sign out", "退出管理端")}
            onClick={() => logout().catch(handle)}
          >
            <LogOut size={17} aria-hidden="true" />
          </Button>
        </header>

        <div className="content" id="main-content" tabIndex={-1}>
          <Routes>
            <Route
              path="/settings/:tab"
              element={<Preferences s={s} profile={p} />}
            />
            <Route path="/profile" element={<Navigate to="/settings/account" replace />} />
            <Route path="/doctor" element={<Doctor s={s} />} />
            <Route
              path="*"
              element={
                !s.signedIn ? (
                  <div className="connect">
                    <Account s={s} />
                  </div>
                ) : (
                  <Routes>
                    <Route path="/" element={<Dashboard s={s} profile={p} />} />
                    <Route path="/search" element={<SearchPage s={s} />} />
                    <Route
                      path="/popular"
                      element={<FeedPage feed="popular" s={s} />}
                    />
                    <Route
                      path="/recommended"
                      element={<FeedPage feed="recommended" s={s} />}
                    />
                    <Route
                      path="/favorites"
                      element={<FeedPage feed="favorites" s={s} />}
                    />
                    <Route
                      path="/history"
                      element={<FeedPage feed="history" s={s} />}
                    />
                    <Route path="/files" element={<FilesPage />} />
                    <Route path="*" element={<Dashboard s={s} profile={p} />} />
                  </Routes>
                )
              }
            />
          </Routes>
        </div>
      </main>

      <CommandPalette />
    </div>
  );
}

function App() {
  const session = useAPI<Session>("session");
  const settings = useAPI<Settings>(
    "settings",
    Boolean(session.data?.authenticated),
  );
  const { notice, error, locale, theme } = ui();

  useEffect(() => {
    const p = settings.data?.options;
    if (p) ui.setState({ locale: p.Locale, theme: p.Theme, view: p.View });
  }, [settings.data?.options]);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    document.documentElement.lang = language(locale) ? "zh-CN" : "en";
    writeStorage("theme", theme);
    writeStorage("locale", locale);

    const dark =
      theme === "dark" ||
      (theme === "system" &&
        window.matchMedia("(prefers-color-scheme: dark)").matches);
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", dark ? "#06091a" : "#f3f6fb");
  }, [locale, theme]);

  if (session.isError || settings.isError) {
    return (
      <div className="gate">
        <Button onClick={() => location.reload()}>
          {language(locale) ? "重试" : "Retry"}
        </Button>
      </div>
    );
  }

  return (
    <>
      {!session.data || (session.data.authenticated && !settings.data) ? (
        <div className="gate">
          <LoaderCircle className="animate-spin" aria-hidden="true" />
        </div>
      ) : session.data.authenticated && settings.data ? (
        <Library s={settings.data} />
      ) : (
        <SignIn setup={session.data.setup} />
      )}
      {notice && (
        <div className="toast" role="status" aria-live="polite">
          {error ? (
            <AlertCircle size={17} aria-hidden="true" />
          ) : (
            <CheckCircle2 size={17} aria-hidden="true" />
          )}
          {notice}
        </div>
      )}
    </>
  );
}

createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={client}>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </QueryClientProvider>,
);
