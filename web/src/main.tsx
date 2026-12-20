import {
  lazy,
  Suspense,
  useEffect,
  useLayoutEffect,
  useState,
  type FormEvent,
} from "react";
import { createRoot } from "react-dom/client";
import {
  createBrowserRouter,
  RouterProvider,
  NavLink,
  Navigate,
  Route,
  Routes,
  useLocation,
} from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import {
  Activity,
  ChartNoAxesCombined,
  AlertCircle,
  ArrowRight,
  X,
  CheckCircle2,
  Compass,
  Eye,
  EyeOff,
  Flame,
  Globe2,
  Heart,
  History,
  LoaderCircle,
  LogOut,
  Menu,
  PanelLeft,
  CircleHelp,
  Search,
  Settings as SettingsIcon,
  Sparkles,
  Command,
} from "lucide-react";
import {
  api,
  client,
  handle,
  language,
  msg,
  ui,
  useAPI,
  useT,
  writeStorage,
  type Profile,
  type Session,
  type Settings,
} from "./api";
import * as Dialog from "@radix-ui/react-dialog";
import mark from "./mark.svg?no-inline";
import { Illustration } from "./components/Illustration";
import { Artwork } from "./components/Artwork";
import { DraftGuard } from "./components/DraftGuard";
import { ThemeButton } from "./components/ThemeButton";
import { HelpDialog } from "./components/HelpDialog";
import { CommandPalette } from "./components/CommandPalette";
import { Button } from "./components/ui/button";
import { Discover } from "./pages/Discover";
import { FeedPage } from "./pages/FeedPage";
import "./style.css";

const commandKeys = /Mac|iPhone|iPad/.test(navigator.platform)
  ? "⌘ K"
  : "Ctrl K";
const FilesPage = lazy(() => import("./pages/FilesPage"));
const Doctor = lazy(() => import("./pages/Doctor"));
const Preferences = lazy(() => import("./pages/Preferences"));
const SearchPage = lazy(() => import("./pages/SearchPage"));
const Dashboard = lazy(() => import("./pages/Dashboard"));

function Brand() {
  return (
    <div className="brand" translate="no">
      <svg width="36" height="36" viewBox="0 0 40 40" aria-hidden="true">
        <use href={mark + "#logo"} />
      </svg>
      <strong>zlib</strong>
    </div>
  );
}

function SignInControls() {
  const locale = ui((state) => state.locale);
  const t = useT();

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
      <ThemeButton />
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
      document.querySelector<HTMLInputElement>('[name="Password"]')?.focus();
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="gate">
      <div className="gate-card">
        <aside>
          <Artwork login />
          <Brand />
        </aside>
        <section>
          <header>
            <Brand />
            <SignInControls />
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
                  autoFocus={matchMedia("(pointer:fine)").matches}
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
                  aria-invalid={
                    error === "invalid_login" || error === "password_length"
                  }
                  aria-describedby={error ? "signin-error" : undefined}
                  type={show ? "text" : "password"}
                  autoFocus={!setup && matchMedia("(pointer:fine)").matches}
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
            {error && (
              <p role="alert" id="signin-error">
                {msg(error)}
              </p>
            )}
            <Button disabled={busy}>
              {busy ? (
                <LoaderCircle className="animate-spin" aria-hidden="true" />
              ) : setup ? (
                t("Create admin password", "创建管理密码")
              ) : (
                t("Sign in", "登录")
              )}
              <ArrowRight data-icon="inline-end" aria-hidden="true" />
            </Button>
          </form>
        </section>
      </div>
    </div>
  );
}

function Library({ s }: { s: Settings }) {
  const t = useT();

  const loc = useLocation();
  const page = new URLSearchParams(loc.search).get("page");
  const collapsed = ui((state) => state.collapsed);
  const mobile = ui((state) => state.mobile);
  const [help, setHelp] = useState(false);
  const [leaving, setLeaving] = useState(false);
  useEffect(
    () => writeStorage("zlib_rail", collapsed ? "closed" : "open"),
    [collapsed],
  );
  const profile = useAPI<Profile>("profile", s.signedIn);
  const p = profile.data;

  useEffect(() => {
    ui.setState({ mobile: false });
  }, [loc]);

  useLayoutEffect(() => {
    window.scrollTo(0, 0);
  }, [loc.pathname, page]);

  useEffect(() => {
    const desktop = matchMedia("(min-width: 861px)");
    function closeMenu() {
      ui.setState({ mobile: false });
    }
    function onKey(e: KeyboardEvent) {
      if (
        ui.getState().mobile ||
        (!ui.getState().paletteOpen &&
          document.querySelector('[role="dialog"]'))
      )
        return;
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        ui.setState({ paletteOpen: !ui.getState().paletteOpen });
        return;
      }
      if (
        (e.key === "/" || e.key === "?") &&
        !e.isComposing &&
        !e.metaKey &&
        !e.ctrlKey &&
        !e.altKey &&
        !e.defaultPrevented
      ) {
        const tag = (e.target as HTMLElement | null)?.tagName;
        if (
          (e.target as HTMLElement | null)?.isContentEditable ||
          tag === "INPUT" ||
          tag === "TEXTAREA" ||
          tag === "SELECT" ||
          document.querySelector('[role="dialog"]')
        ) {
          return;
        }
        e.preventDefault();
        if (e.key === "?") setHelp(true);
        else ui.setState({ paletteOpen: true });
      }
    }
    window.addEventListener("keydown", onKey);
    desktop.addEventListener("change", closeMenu);
    return () => {
      window.removeEventListener("keydown", onKey);
      desktop.removeEventListener("change", closeMenu);
    };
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
        ["/dashboard", ChartNoAxesCombined, t("Dashboard", "仪表盘")],
        ["/favorites", Heart, t("Favorites", "收藏")],
        ["/history", History, t("Downloads", "下载历史")],
      ] as const,
    },
    {
      title: t("System", "系统"),
      items: [
        ["/settings", SettingsIcon, t("Settings", "设置")],
        ["/doctor", Activity, t("Diagnostics", "网络诊断")],
      ] as const,
    },
  ];

  function signOut() {
    ui.setState({ mobile: false });
    if (ui.getState().drafts) setLeaving(true);
    else logout().catch(handle);
  }

  async function logout() {
    setLeaving(false);
    await api("session/logout", {});
    client.clear();
    location.assign("/");
  }

  const activePage = groups
    .flatMap((group) => [...group.items])
    .find(
      ([path]) =>
        path === loc.pathname ||
        (path === "/settings" && loc.pathname.startsWith("/settings/")),
    )?.[2];
  useEffect(() => {
    const title =
      loc.pathname === "/files"
        ? t("Server library", "服务器书库")
        : (activePage ?? t("Library", "书库"));
    document.title = title + " · zlib";
  }, [activePage, loc.pathname, t]);

  const navigation = (s.signedIn ? groups : groups.slice(-1)).map((group) => (
    <div className="rail-group" key={group.title}>
      <div className="rail-group-label">{group.title}</div>
      <nav aria-label={group.title}>
        {group.items.map(([path, Icon, label]) => (
          <NavLink
            aria-label={label}
            key={path}
            title={label}
            to={path}
            end={path === "/"}
          >
            <Icon size={17} aria-hidden="true" />
            <span>{label}</span>
          </NavLink>
        ))}
      </nav>
    </div>
  ));
  const railLinks = (
    <>
      <div className="rail-pages">{navigation.slice(0, -1)}</div>
      {navigation.at(-1)}
    </>
  );

  return (
    <div className={collapsed ? "shell compact" : "shell"}>
      <a className="skip-link" href="#main-content">
        {t("Skip to content", "跳到正文")}
      </a>
      <aside className="rail desktop">
        <div className="rail-top">
          <Brand />
        </div>
        {railLinks}
      </aside>

      <main>
        <header className="toolbar">
          <Button
            className="desktop"
            size="icon"
            variant="ghost"
            aria-expanded={!collapsed}
            title={t("Toggle sidebar", "切换侧栏")}
            aria-label={t("Toggle sidebar", "切换侧栏")}
            onClick={() => ui.setState({ collapsed: !collapsed })}
          >
            <PanelLeft size={18} aria-hidden="true" />
          </Button>
          <Dialog.Root
            open={mobile}
            onOpenChange={(mobile) => ui.setState({ mobile })}
          >
            <Dialog.Trigger asChild>
              <Button
                className="phone"
                size="icon"
                variant="ghost"
                aria-label={t("Menu", "菜单")}
              >
                <Menu size={20} aria-hidden="true" />
              </Button>
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="scrim rail-scrim" />
              <Dialog.Content
                className="rail drawer"
                aria-describedby={undefined}
              >
                <Dialog.Title className="sr-only">
                  {t("Menu", "菜单")}
                </Dialog.Title>
                <div className="rail-top">
                  <Brand />
                  <Dialog.Close asChild>
                    <Button
                      size="icon"
                      variant="ghost"
                      aria-label={t("Close navigation", "关闭导航")}
                    >
                      <X size={20} />
                    </Button>
                  </Dialog.Close>
                </div>
                {railLinks}
                <Button
                  className="drawer-signout"
                  variant="ghost"
                  onClick={signOut}
                >
                  <LogOut size={17} aria-hidden="true" />
                  {t("Sign out", "退出管理端")}
                </Button>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>
          <div className="phone">
            <Brand />
          </div>
          <button
            type="button"
            className="command-trigger"
            aria-haspopup="dialog"
            title={t("Open quick search and commands", "打开快速搜索与命令")}
            aria-label={t("Commands", "命令面板") + " " + commandKeys}
            aria-keyshortcuts="Control+k Meta+k /"
            onClick={(event) => {
              // WebKit leaves pointer-activated buttons unfocused.
              event.currentTarget.focus({ preventScroll: true });
              ui.setState({ paletteOpen: true });
            }}
          >
            <Command size={17} aria-hidden="true" />
            <span>{t("Commands", "命令面板")}</span>{" "}
            <kbd className="toolbar-kbd">{commandKeys}</kbd>
          </button>
          {p?.quota_known && (
            <div
              className="quota-status tabular"
              title={t("Daily downloads remaining", "今日剩余下载次数")}
            >
              <svg
                className="quota-gauge"
                width="19"
                height="19"
                viewBox="0 0 20 20"
                fill="none"
                aria-hidden="true"
              >
                <circle
                  cx="10"
                  cy="10"
                  r="7"
                  stroke="var(--line-strong)"
                  strokeWidth="3"
                />
                <circle
                  cx="10"
                  cy="10"
                  r="7"
                  stroke="currentColor"
                  strokeWidth="3"
                  strokeLinecap="round"
                  transform="rotate(-90 10 10)"
                  pathLength="100"
                  strokeDasharray={`${Math.min(100, Math.max(0, (100 * p.daily_remaining) / Math.max(1, p.daily_allowed)))} 100`}
                />
              </svg>
              <span className="desktop">
                {t(
                  `${p.daily_remaining} of ${p.daily_allowed} downloads left today`,
                  `今日剩余下载次数 ${p.daily_remaining} / ${p.daily_allowed}`,
                )}
              </span>
              <span
                className="phone"
                aria-label={t("Daily downloads remaining", "今日剩余下载次数")}
              >
                {p.daily_remaining}/{p.daily_allowed}
              </span>
            </div>
          )}
          <ThemeButton signedIn />
          <Button
            size="icon"
            variant="ghost"
            aria-label={t("Help", "使用帮助")}
            title={t("Help (?)", "使用帮助 (?)")}
            aria-haspopup="dialog"
            aria-keyshortcuts="?"
            onClick={(event) => {
              event.currentTarget.focus({ preventScroll: true });
              setHelp(true);
            }}
          >
            <CircleHelp size={18} aria-hidden="true" />
          </Button>
          <Button
            className="desktop"
            size="icon"
            variant="ghost"
            aria-label={t("Sign out", "退出管理端")}
            title={t("Sign out", "退出管理端")}
            onClick={signOut}
          >
            <LogOut size={17} aria-hidden="true" />
          </Button>
        </header>

        <div className="content" id="main-content" tabIndex={-1}>
          <Suspense
            fallback={
              <div className="page-loading" role="status">
                <LoaderCircle
                  size={20}
                  className="animate-spin"
                  aria-hidden="true"
                />
                {t("Loading…", "加载中…")}
              </div>
            }
          >
            <Routes>
              {["/settings", "/config", "/profile"].map((path) => (
                <Route
                  key={path}
                  path={path}
                  element={<Navigate to="/settings/account" replace />}
                />
              ))}
              <Route
                path="/config/:tab"
                element={
                  <Navigate
                    to={
                      loc.pathname.replace(/^\/config\//i, "/settings/") +
                      loc.search
                    }
                    replace
                  />
                }
              />
              <Route
                path="/settings/:tab"
                element={<Preferences s={s} profile={p} />}
              />
              <Route path="/files" element={<FilesPage s={s} />} />
              <Route path="/doctor" element={<Doctor s={s} />} />
              {s.signedIn ? (
                <>
                  <Route path="/" element={<Discover s={s} profile={p} />} />
                  <Route path="/dashboard" element={<Dashboard s={s} />} />
                  <Route path="/search" element={<SearchPage s={s} />} />
                  {(
                    ["popular", "recommended", "favorites", "history"] as const
                  ).map((feed) => (
                    <Route
                      key={feed}
                      path={"/" + feed}
                      element={<FeedPage key={feed} feed={feed} s={s} />}
                    />
                  ))}
                  <Route path="*" element={<Navigate to="/" replace />} />
                </>
              ) : (
                <Route
                  path="*"
                  element={<Navigate to="/settings/account" replace />}
                />
              )}
            </Routes>
          </Suspense>
        </div>
      </main>

      <CommandPalette defaults={s.options} connected={s.signedIn} />
      {help && <HelpDialog close={() => setHelp(false)} />}
      <DraftGuard
        signingOut={leaving}
        stay={() => setLeaving(false)}
        confirmLogout={() => logout().catch(handle)}
      />
    </div>
  );
}

function LoadError({ page = false }: { page?: boolean }) {
  const t = useT();
  return (
    <main className="gate bootstrap-error">
      <section className="panel">
        <Illustration name="network" />
        <h1>
          {page
            ? t("Page unavailable", "页面加载失败")
            : t("Can’t reach the server", "无法连接到服务器")}
        </h1>
        <p role="alert">
          {page
            ? t(
                "Reload to get the latest version of this page.",
                "请刷新页面，加载最新版本。",
              )
            : t(
                "Check the server address and your connection, then try again.",
                "请确认服务地址和网络连接正常，然后重试。",
              )}
        </p>
        <Button onClick={() => location.reload()}>{t("Retry", "重试")}</Button>
      </section>
    </main>
  );
}

function App() {
  const t = useT();
  const session = useAPI<Session>("session");
  const settings = useAPI<Settings>(
    "settings",
    Boolean(session.data?.authenticated),
  );
  const {
    notice,
    error,
    locale,
    theme,
    palette,
    previewTheme,
    previewPalette,
  } = ui();
  const options = settings.data?.options;

  useLayoutEffect(() => {
    if (options)
      ui.setState({
        locale: options.Locale,
        theme: options.Theme,
        palette: options.Palette || "teal",
      });
  }, [options]);
  useLayoutEffect(() => {
    if (options?.View) ui.setState({ view: options.View });
  }, [options?.View]);

  useEffect(() => {
    writeStorage("theme", theme);
    writeStorage("palette", palette);
    writeStorage("locale", locale);
  }, [locale, theme, palette]);

  useLayoutEffect(() => {
    document.documentElement.dataset.theme = previewTheme ?? theme;
    document.documentElement.dataset.palette = previewPalette ?? palette;
    document.documentElement.lang = language(locale) ? "zh-CN" : "en";

    const scheme = window.matchMedia("(prefers-color-scheme: dark)");
    function updateChrome() {
      const meta = document.querySelector('meta[name="theme-color"]');
      meta?.setAttribute(
        "content",
        getComputedStyle(document.body).backgroundColor,
      );
    }
    updateChrome();
    scheme.addEventListener("change", updateChrome);
    return () => scheme.removeEventListener("change", updateChrome);
  }, [locale, theme, palette, previewTheme, previewPalette]);

  if (
    (!session.data && session.isError) ||
    (!settings.data && settings.isError)
  ) {
    return <LoadError />;
  }

  return (
    <>
      {!session.data || (session.data.authenticated && !settings.data) ? (
        <div
          className="gate"
          role="status"
          aria-label={t("Opening library", "正在打开书库")}
        >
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

const router = createBrowserRouter([
  { path: "*", element: <App />, errorElement: <LoadError page /> },
]);

createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={client}>
    <RouterProvider router={router} />
  </QueryClientProvider>,
);
