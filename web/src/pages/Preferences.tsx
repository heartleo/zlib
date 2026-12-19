import { useState, type FormEvent } from "react";
import { NavLink, useParams, Link } from "react-router-dom";
import { QRCodeSVG } from "qrcode.react";
import {
  Activity,
  Check,
  Copy,
  ExternalLink,
  LoaderCircle,
  Settings2,
} from "lucide-react";
import {
  api,
  handle,
  msg,
  refresh,
  toast,
  useAPI,
  useT,
  type Options,
  type Profile,
  type Session,
  type Settings,
} from "../api";
import {
  formatBadgeClass,
  parseCsvList,
  SEARCH_FORMATS,
  SEARCH_LANGUAGES,
  SEARCH_SORTS,
  toggleListValue,
} from "../lib/catalog";
import { Button } from "../components/ui/button";

function Action({
  title,
  run,
}: {
  title: string;
  run: () => Promise<unknown>;
}) {
  const [busy, set] = useState(false);
  return (
    <Button
      type="button"
      variant="outline"
      disabled={busy}
      onClick={() => {
        set(true);
        run()
          .then(() => refresh())
          .catch(handle)
          .finally(() => set(false));
      }}
    >
      {busy && (
        <LoaderCircle className="animate-spin" size={16} aria-hidden="true" />
      )}
      {title}
    </Button>
  );
}

export function Account({ s, profile }: { s: Settings; profile?: Profile }) {
  const t = useT();
  const [busy, set] = useState(false);
  const [error, fail] = useState("");

  async function login(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    set(true);
    fail("");
    try {
      await api("login", Object.fromEntries(new FormData(e.currentTarget)));
      location.assign("/");
    } catch (err) {
      fail((err as Error).message);
    } finally {
      set(false);
    }
  }

  if (!s.signedIn) {
    return (
      <form onSubmit={login} className="stack">
        <h2>{t("Connect Z-Library", "连接 Z-Library")}</h2>
        <p>
          {t(
            "Sign in to search books and browse recommendations.",
            "登录后即可搜索图书和查看推荐。",
          )}
        </p>
        <label>
          {t("Email", "邮箱")}
          <input
            type="email"
            name="Email"
            required
            spellCheck={false}
            autoComplete="username"
            placeholder="you@example.com"
          />
        </label>
        <label>
          {t("Z-Library password", "Z-Library 密码")}
          <input
            type="password"
            name="Password"
            required
            autoComplete="current-password"
          />
        </label>
        <label>
          {t("Mirror", "镜像域名")}
          <select name="Domain" defaultValue={s.options.Domain}>
            <option value="">{t("Automatic", "自动发现")}</option>
            {s.domains.map((d) => (
              <option key={d}>{d}</option>
            ))}
          </select>
        </label>
        {error && <p role="alert">{msg(error)}</p>}
        <Button disabled={busy}>
          {busy && (
            <LoaderCircle
              size={17}
              className="animate-spin"
              aria-hidden="true"
            />
          )}
          {t("Connect", "登录")}
        </Button>
        <Link className="more" to="/doctor">
          {t("Check mirror availability", "检测可用镜像")}
        </Link>
      </form>
    );
  }

  const used =
    profile?.daily_amount ??
    Math.max(
      0,
      (profile?.daily_allowed ?? 0) - (profile?.daily_remaining ?? 0),
    );
  const allowed = Math.max(1, profile?.daily_allowed ?? 1);
  const pct = profile?.quota_known
    ? Math.min(100, Math.max(0, Math.round((used / allowed) * 100)))
    : 0;

  return (
    <div className="stack">
      <div className="glass-card flex flex-col gap-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3>{profile?.name || "Z-Library"}</h3>
            <small>{profile?.email}</small>
          </div>
          {s.domain && (
            <span className="pill-link" translate="no">
              {s.domain}
            </span>
          )}
        </div>

        {profile?.quota_known && (
          <div>
            <div className="mb-1.5 flex items-center justify-between text-xs">
              <span className="font-semibold uppercase tracking-wider text-[var(--muted-soft)]">
                {t("Daily downloads", "今日下载额度")}
              </span>
              <span className="tabular font-semibold text-[var(--text)]">
                {t(
                  `${profile.daily_remaining} left (${used} / ${profile.daily_allowed} used)`,
                  `剩余 ${profile.daily_remaining}（已用 ${used} / ${profile.daily_allowed}）`,
                )}
              </span>
            </div>
            <div className="quota-bar" aria-hidden="true">
              <span style={{ width: `${pct}%` }} />
            </div>
          </div>
        )}

        <div className="detail-panel">
          <dl>
            {[
              [t("Mirror", "当前镜像"), s.domain],
              [t("Kindle email", "Kindle 邮箱"), profile?.kindle_email],
              [
                t("Plan", "账号等级"),
                profile?.premium === undefined
                  ? ""
                  : profile.premium
                    ? "Premium"
                    : t("Standard", "标准账号"),
              ],
              [
                t("Email confirmed", "邮箱已验证"),
                profile?.confirmed === undefined
                  ? ""
                  : profile.confirmed
                    ? t("Yes", "是")
                    : t("No", "否"),
              ],
              [
                t("Donation", "捐赠状态"),
                profile?.donations_active === undefined
                  ? ""
                  : profile.donations_active
                    ? t("Active", "有效")
                    : t("Inactive", "未激活"),
              ],
              [t("Donation expires", "捐赠有效期"), profile?.donations_expire],
            ].map(
              ([k, v]) =>
                v && (
                  <div key={k}>
                    <dt>{k}</dt>
                    <dd className="tabular">{v}</dd>
                  </div>
                ),
            )}
          </dl>
        </div>
      </div>

      <Action
        title={t("Disconnect Z-Library", "退出 Z-Library")}
        run={async () => {
          await api("logout", {});
          location.assign("/");
        }}
      />
    </div>
  );
}

type Probe = {
  domain: string;
  status: string;
  http_status: number;
  final_url?: string;
};

export function Doctor({ s }: { s: Settings }) {
  const t = useT();
  const d = useAPI<Probe[]>("doctor", false);
  const [switching, setSwitching] = useState("");
  const reachable = d.data?.filter((c) => Boolean(c.final_url)).length || 0;

  async function applyMirror(mirror: string) {
    setSwitching(mirror);
    try {
      await api("settings", { Options: { ...s.options, Domain: mirror } }, "PUT");
      await refresh();
      toast(t(`Mirror set to ${mirror}`, `已切换镜像为 ${mirror}`));
    } catch (e) {
      handle(e);
    } finally {
      setSwitching("");
    }
  }

  return (
    <div className="stack">
      <div className="page-head">
        <div className="page-title">
          <div className="page-icon">
            <Activity size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>{t("Network diagnostics", "网络诊断")}</h1>
            <div className="page-sub">
              {t(
                "Test trusted mirrors without sending your account credentials.",
                "检测受信任的镜像，不发送账号凭证。",
              )}
            </div>
          </div>
        </div>
      </div>

      <div className="glass-card flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2 text-xs">
          <span className="pill-link">
            {t("Active mirror:", "当前镜像：")}
            <strong translate="no">{s.domain || t("Automatic", "自动发现")}</strong>
          </span>
          <span className="pill-link">
            {t("Proxy:", "代理：")}
            <strong>
              {s.configured.Proxy ? t("Configured", "已配置") : t("Direct", "直连")}
            </strong>
          </span>
          {d.data && (
            <span className="pill-link tabular">
              {t(
                `${reachable} of ${d.data.length} reachable`,
                `${reachable} / ${d.data.length} 个可用`,
              )}
            </span>
          )}
        </div>
        <Button disabled={d.isFetching} onClick={() => d.refetch()}>
          {d.isFetching && (
            <LoaderCircle className="animate-spin" size={16} aria-hidden="true" />
          )}
          {t("Check mirrors", "检测镜像")}
        </Button>
      </div>

      {d.error && <p role="alert">{msg(d.error.message)}</p>}

      {d.data && (
        <div className="glass-card flex flex-col gap-3">
          {d.data.map((c) => (
            <div key={c.domain} className="probe first:border-t-0 first:pt-0">
              <strong translate="no">{c.domain}</strong>
              <span>
                {c.final_url ? <Check size={16} aria-hidden="true" /> : null}
                {c.status} {c.http_status || ""}
              </span>
              {c.final_url && (
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    size="xs"
                    variant={s.options.Domain === c.final_url ? "subtle" : "outline"}
                    disabled={!!switching}
                    onClick={() => applyMirror(c.final_url!)}
                  >
                    {switching === c.final_url && (
                      <LoaderCircle
                        size={12}
                        className="animate-spin"
                        aria-hidden="true"
                      />
                    )}
                    {s.options.Domain === c.final_url
                      ? t("Active", "当前使用")
                      : t("Use mirror", "启用镜像")}
                  </Button>
                  <Link
                    className="more text-xs"
                    to={"/settings/domain?mirror=" + encodeURIComponent(c.final_url)}
                  >
                    {t("Select", "选择")}
                  </Link>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function Metadata() {
  const t = useT();
  const { data, error } = useAPI<Record<string, string | boolean>>("metadata");
  if (error) return <p role="alert">{msg(error.message)}</p>;
  if (!data) return <LoaderCircle className="animate-spin" aria-hidden="true" />;
  const fields = [
    ["sources", t("Sources in order", "来源顺序")],
    ["results", t("Result limit", "结果数量")],
    ["google", "Google Books API key"],
    ["weread", t("WeRead API key", "微信读书 API 密钥")],
  ];
  return (
    <div className="stack">
      <p>
        {t(
          "Used by metadata tools on the next CLI or TUI launch. Environment variables take precedence.",
          "下次启动 CLI 或 TUI 时应用，环境变量优先。",
        )}
      </p>
      {fields.map(([key, title]) => {
        const secret = key === "google" || key === "weread";
        return (
          <form
            key={key}
            className="glass-card stack"
            onSubmit={async (e) => {
              e.preventDefault();
              const f = e.currentTarget;
              const value = String(new FormData(f).get("value") || "");
              if (secret && !value) return;
              try {
                await api("metadata", { key, value }, "PUT");
                if (secret) f.reset();
                await refresh();
                toast(t("Saved", "已保存"));
              } catch (err) {
                handle(err);
              }
            }}
          >
            <label>
              {title}
              <input
                name="value"
                spellCheck={false}
                type={
                  secret ? "password" : key === "results" ? "number" : "text"
                }
                autoComplete="off"
                defaultValue={secret ? "" : String(data[key] || "")}
                placeholder={
                  secret
                    ? data[key]
                      ? t("Configured", "已配置")
                      : t("Not configured", "尚未配置")
                    : key === "sources"
                      ? "google,openlibrary"
                      : ""
                }
              />
            </label>
            <div className="flex gap-2">
              <Button>{t("Save", "保存")}</Button>
              {secret && data[key] && (
                <Action
                  title={t("Clear", "清除")}
                  run={() => api("metadata", { key, value: "" }, "PUT")}
                />
              )}
            </div>
          </form>
        );
      })}
    </div>
  );
}

function Security() {
  const t = useT();
  const session = useAPI<Session>("session");
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = e.currentTarget;
    try {
      await api("session/password", Object.fromEntries(new FormData(f)));
      f.reset();
      await refresh();
      toast(t("Password updated", "密码已更新"));
    } catch (err) {
      handle(err);
    }
  }
  return (
    <form className="glass-card stack" onSubmit={submit}>
      <label>
        {t("Current password", "当前管理密码")}
        <input
          name="Current"
          type="password"
          required
          autoComplete="current-password"
        />
      </label>
      <label>
        {t("New password", "新密码")}
        <input
          name="Password"
          type="password"
          required
          minLength={12}
          autoComplete="new-password"
        />
      </label>
      <Button>{t("Change password", "修改密码")}</Button>
      <h3 className="tabular">
        {t("Active sessions", "活跃会话")} · {session.data?.sessions}
      </h3>
      <p>
        {t("Expires", "本次会话失效时间")}{" "}
        {session.data?.expires &&
          new Date(session.data.expires).toLocaleString()}
      </p>
      <Action
        title={t("Sign out other devices", "退出其他设备")}
        run={() => api("session/revoke", {})}
      />
    </form>
  );
}

function WeRead({ connected }: { connected: boolean }) {
  const t = useT();
  const [url, set] = useState("");
  return (
    <>
      {connected ? (
        <Action
          title={t("Disconnect WeRead", "退出微信读书")}
          run={() => api("weread/logout", {})}
        />
      ) : (
        <>
          <Action
            title={t("Get login QR code", "获取登录二维码")}
            run={async () =>
              set((await api<{ url: string }>("weread/start", {})).url)
            }
          />
          {url && (
            <>
              <div className="w-fit rounded-xl bg-white p-3">
                <QRCodeSVG value={url} marginSize={2} />
              </div>
              <p>
                {t(
                  "Scan in WeChat, then confirm on your phone.",
                  "请使用微信扫码并在手机确认。",
                )}
              </p>
              <Action
                title={t("Finish authorization", "完成授权")}
                run={() => api("weread/confirm", {})}
              />
            </>
          )}
        </>
      )}
    </>
  );
}

export function Preferences({
  s,
  profile,
}: {
  s: Settings;
  profile?: Profile;
}) {
  const { tab } = useParams();
  const t = useT();
  const tabs: Record<string, string> = {
    account: t("Account", "账号"),
    domain: t("Domain", "域名"),
    network: t("Network", "网络"),
    search: t("Search", "搜索"),
    download: t("Download", "下载"),
    metadata: t("Metadata", "元数据"),
    kindle: "Kindle",
    weread: t("WeRead", "微信读书"),
    opds: "OPDS",
    appearance: t("Appearance", "外观"),
    security: t("Security", "安全"),
    about: t("About", "关于"),
  };
  return (
    <>
      <div className="page-head">
        <div className="page-title">
          <div className="page-icon">
            <Settings2 size={19} aria-hidden="true" />
          </div>
          <div>
            <h1>{t("Settings", "设置")}</h1>
            <div className="page-sub">
              {t(
                "Manage Z-Library connection, search defaults, OPDS, and delivery",
                "管理 Z-Library 连接、默认搜索筛选、OPDS 书库与发送目标",
              )}
            </div>
          </div>
        </div>
      </div>

      <div className="preferences">
        <nav aria-label={t("Settings sections", "设置分组")}>
          {Object.entries(tabs).map(([key, title]) => (
            <NavLink key={key} to={"/settings/" + key}>
              {title}
            </NavLink>
          ))}
        </nav>
        <section>
          <h2>{tabs[tab || "account"]}</h2>
          {tab === "account" ? (
            <Account s={s} profile={profile} />
          ) : tab === "metadata" ? (
            <Metadata />
          ) : tab === "security" ? (
            <Security />
          ) : tab === "about" ? (
            <div className="glass-card stack">
              <p translate="no">zlib {s.version}</p>
              <a
                className="more"
                href="https://github.com/heartleo/zlib"
                target="_blank"
                rel="noreferrer"
              >
                GitHub <ExternalLink size={15} aria-hidden="true" />
              </a>
            </div>
          ) : (
            <Editor
              s={s}
              key={tab + JSON.stringify(s.options)}
              tab={tab || ""}
            />
          )}
        </section>
      </div>
    </>
  );
}

function Editor({ tab, s }: { tab: string; s: Settings }) {
  const t = useT();
  const mirror = new URLSearchParams(location.search).get("mirror");
  const [o, set] = useState<Options>({
    ...s.options,
    Domain: tab === "domain" && mirror ? mirror : s.options.Domain,
  });
  const [secrets, update] = useState<Record<string, string>>({});
  const [busy, wait] = useState(false);

  const change = (v: Partial<Options>) => set({ ...o, ...v });
  const k = o.Kindle;
  const kindle = (v: Partial<Options["Kindle"]>) =>
    change({ Kindle: { ...k, ...v } });

  const secret = (key: string, label: string) => (
    <label>
      {label}
      <input
        autoComplete="new-password"
        type="password"
        value={secrets[key] || ""}
        placeholder={
          s.configured[key]
            ? t("Configured · Leave blank to keep", "已配置，留空保持不变")
            : t("Not configured", "尚未配置")
        }
        onChange={(e) => {
          const n = { ...secrets };
          if (e.target.value) n[key] = e.target.value;
          else delete n[key];
          update(n);
        }}
      />
      {s.configured[key] && (
        <span className="check">
          <input
            type="checkbox"
            checked={secrets[key] === ""}
            onChange={(e) => {
              const n = { ...secrets };
              if (e.target.checked) n[key] = "";
              else delete n[key];
              update(n);
            }}
          />
          {t("Clear saved value", "清除已保存的值")}
        </span>
      )}
    </label>
  );

  const choose = (
    label: string,
    key: "Locale" | "View" | "Theme" | "Layout",
    items: string[][],
  ) => (
    <label>
      {label}
      <select
        value={o[key]}
        onChange={(e) => change({ [key]: e.target.value })}
      >
        {items.map(([v, n]) => (
          <option value={v} key={v}>
            {n}
          </option>
        ))}
      </select>
    </label>
  );

  async function submit(e: FormEvent) {
    e.preventDefault();
    wait(true);
    try {
      await api("settings", { Options: o, ...secrets }, "PUT");
      update({});
      await refresh();
      toast(t("Settings saved", "已保存"));
    } catch (err) {
      handle(err);
    } finally {
      wait(false);
    }
  }

  const addr = (s.options.Origin || location.origin) + "/opds/";
  const selectedLangs = parseCsvList(o.Language);
  const selectedFmts = parseCsvList(o.Format);

  return (
    <form className="glass-card stack" onSubmit={submit}>
      {tab === "domain" && (
        <>
          <label>
            {t("Trusted mirror", "受信任的镜像")}
            <input
              list="domains"
              type="url"
              spellCheck={false}
              placeholder={t("Automatic", "自动发现")}
              value={o.Domain}
              onChange={(e) => change({ Domain: e.target.value })}
            />
          </label>
          <datalist id="domains">
            {s.domains.map((d) => (
              <option key={d} value={d} />
            ))}
          </datalist>
          <Link className="more" to="/doctor">
            {t("Check mirrors", "检测镜像")}
          </Link>
        </>
      )}

      {tab === "network" && (
        <>
          {secret("Proxy", t("Z-Library proxy URL", "Z-Library 代理地址"))}
          <label>
            {t("Download retries", "下载重试次数")}
            <input
              type="number"
              min={0}
              max={10}
              value={o.Retries}
              onChange={(e) => change({ Retries: Number(e.target.value) })}
            />
          </label>
        </>
      )}

      {tab === "search" && (
        <>
          <div className="adv-filter-section">
            <div className="adv-filter-label">
              {t("Default languages", "默认语言")}
            </div>
            <div className="chip-row">
              <button
                type="button"
                className="pill-btn"
                aria-pressed={selectedLangs.length === 0}
                onClick={() => change({ Language: "" })}
              >
                {t("All languages", "所有语言")}
              </button>
              {SEARCH_LANGUAGES.map(([code, en, cn]) => (
                <button
                  key={code}
                  type="button"
                  className="pill-btn"
                  aria-pressed={selectedLangs.includes(code)}
                  onClick={() =>
                    change({
                      Language: toggleListValue(selectedLangs, code).join(","),
                    })
                  }
                >
                  {t(en, cn)}
                </button>
              ))}
            </div>
          </div>

          <div className="adv-filter-section">
            <div className="adv-filter-label">
              {t("Default formats", "默认格式")}
            </div>
            <div className="chip-row">
              <button
                type="button"
                className="fmt-filter-pill"
                aria-pressed={selectedFmts.length === 0}
                onClick={() => change({ Format: "" })}
              >
                {t("All formats", "所有格式")}
              </button>
              {SEARCH_FORMATS.map((fmt) => (
                <button
                  key={fmt}
                  type="button"
                  translate="no"
                  className="fmt-filter-pill"
                  aria-pressed={selectedFmts.includes(fmt)}
                  onClick={() =>
                    change({
                      Format: toggleListValue(selectedFmts, fmt).join(","),
                    })
                  }
                >
                  <span className={`fmt-pill ${formatBadgeClass(fmt)}`}>
                    {fmt.toUpperCase()}
                  </span>
                </button>
              ))}
            </div>
          </div>

          <label>
            {t("Default sort order", "默认排序")}
            <select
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

          <label className="check">
            <input
              type="checkbox"
              checked={o.Exact}
              onChange={(e) => change({ Exact: e.target.checked })}
            />
            {t("Exact match by default", "默认精确匹配")}
          </label>
        </>
      )}

      {tab === "download" && (
        <>
          <label>
            {t("Server subfolder", "服务器子目录")}
            <input
              spellCheck={false}
              value={o.Folder}
              placeholder="Books"
              onChange={(e) => change({ Folder: e.target.value })}
            />
            <small>
              {t("Root", "根目录")} · {s.root}
            </small>
          </label>
          {choose(t("File name", "文件命名"), "Layout", [
            ["", t("Original", "原始文件名")],
            ["title-author", t("Title – Author", "书名 – 作者")],
            ["author-title", t("Author – Title", "作者 – 书名")],
            ["title-paren", t("Title (Author)", "书名（作者）")],
          ])}
          <label>
            {t("Custom pattern", "自定义命名规则")}
            <input
              spellCheck={false}
              placeholder="{title} [{authors}]"
              value={
                ["title-author", "author-title", "title-paren"].includes(
                  o.Layout,
                )
                  ? ""
                  : o.Layout
              }
              onChange={(e) => change({ Layout: e.target.value })}
            />
          </label>
        </>
      )}

      {tab === "kindle" && (
        <>
          <label>
            {t("Kindle email", "Kindle 邮箱")}
            <input
              type="email"
              spellCheck={false}
              value={k.to}
              onChange={(e) => kindle({ to: e.target.value })}
            />
          </label>
          <label>
            {t("Sender", "发件邮箱")}
            <input
              type="email"
              spellCheck={false}
              value={k.from}
              onChange={(e) => kindle({ from: e.target.value })}
            />
          </label>
          <label>
            {t("SMTP host", "SMTP 服务器")}
            <input
              spellCheck={false}
              value={k.smtp_host}
              onChange={(e) => kindle({ smtp_host: e.target.value })}
            />
          </label>
          <label>
            {t("Port", "端口")}
            <input
              type="number"
              max={65535}
              value={k.smtp_port || ""}
              onChange={(e) => kindle({ smtp_port: Number(e.target.value) })}
            />
          </label>
          <select
            aria-label="SMTP"
            value={k.smtp_security || ""}
            onChange={(e) => kindle({ smtp_security: e.target.value })}
          >
            <option value="">{t("Automatic", "自动")}</option>
            <option value="tls">TLS</option>
            <option value="starttls">STARTTLS</option>
          </select>
          {secret("SMTP", t("SMTP password", "SMTP 密码"))}
        </>
      )}

      {tab === "weread" && (
        <>
          <WeRead connected={s.weRead} />
          {secret("WeReadProxy", t("WeRead proxy URL", "微信读书代理地址"))}
        </>
      )}

      {tab === "opds" && (
        <>
          <label className="check">
            <input
              type="checkbox"
              checked={o.OPDS}
              onChange={(e) => change({ OPDS: e.target.checked })}
            />
            {t("Enable OPDS", "启用 OPDS")}
          </label>
          <label>
            {t("Reader username", "阅读器用户名")}
            <input
              spellCheck={false}
              required={o.OPDS}
              value={o.User}
              onChange={(e) => change({ User: e.target.value })}
            />
          </label>
          {secret(
            "Reader",
            t(
              "Reader password · 12+ characters",
              "阅读器密码 · 至少 12 个字符",
            ),
          )}
          <label>
            {t("Public origin (optional)", "外部访问地址（可选）")}
            <input
              type="url"
              spellCheck={false}
              placeholder={location.origin}
              value={o.Origin}
              onChange={(e) => change({ Origin: e.target.value })}
            />
          </label>
          {s.options.OPDS && (
            <>
              <div className="w-fit rounded-xl bg-white p-3">
                <QRCodeSVG marginSize={2} value={addr} />
              </div>
              <Button
                variant="outline"
                type="button"
                className="break-all"
                onClick={() =>
                  Promise.resolve()
                    .then(() => navigator.clipboard.writeText(addr))
                    .then(() => toast(t("Copied", "已复制")))
                    .catch(handle)
                }
              >
                <Copy size={16} aria-hidden="true" />
                {addr}
              </Button>
            </>
          )}
        </>
      )}

      {tab === "appearance" && (
        <>
          {choose(t("Theme", "主题"), "Theme", [
            ["system", t("System", "跟随系统")],
            ["light", t("Light", "浅色")],
            ["dark", t("Dark", "深色")],
          ])}
          {choose(t("Language", "语言"), "Locale", [
            ["auto", t("System", "跟随系统")],
            ["en", "English"],
            ["zh", "简体中文"],
          ])}
          {choose(t("View", "视图"), "View", [
            ["grid", t("Grid", "网格")],
            ["list", t("List", "列表")],
          ])}
        </>
      )}

      <Button className="min-w-24 justify-self-start" disabled={busy}>
        {busy ? (
          <LoaderCircle className="animate-spin" aria-hidden="true" />
        ) : (
          t("Save", "保存")
        )}
      </Button>
    </form>
  );
}
