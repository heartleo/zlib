import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import {
  Check,
  CircleAlert,
  CircleDashed,
  LoaderCircle,
  ScanLine,
} from "lucide-react";
import {
  api,
  handle,
  msg,
  refresh,
  toast,
  ui,
  useT,
  type Settings,
} from "../api";
import { Button } from "../components/ui/button";
import { Illustration } from "../components/Illustration";
import { checkMirrors, type Probe } from "../lib/diagnostics";

export default function Doctor({ s }: { s: Settings }) {
  const t = useT();
  const [progress, setProgress] = useState<Probe[]>([]);
  const d = useQuery({
    queryKey: ["doctor"],
    enabled: false,
    queryFn: ({ signal }) => checkMirrors(signal, setProgress),
  });
  const [switching, setSwitching] = useState("");
  const writing = ui((state) => state.writingPreferences);
  const rows = d.isFetching ? progress : d.error ? undefined : d.data;
  const reachable = rows?.filter((c) => c.final_url).length ?? 0;
  const checked = rows?.filter((c) => c.status).length ?? 0;

  function startCheck() {
    setProgress(s.domains.map((domain) => ({ domain })));
    void d.refetch({ cancelRefetch: false });
  }

  async function applyMirror(mirror: string) {
    if (writing) return;
    ui.setState({ writingPreferences: true });
    setSwitching(mirror);
    try {
      await api(
        "settings",
        { Options: { ...s.options, Domain: mirror } },
        "PUT",
      );
      await refresh();
      toast(t(`Mirror set to ${mirror}`, `已切换镜像为 ${mirror}`));
    } catch (e) {
      handle(e);
    } finally {
      setSwitching("");
      ui.setState({ writingPreferences: false });
    }
  }

  const labels: Record<string, string> = {
    healthy: t("Unverified response", "无法确认服务"),
    challenged: t("Verification required", "需要验证"),
    diamwall_blocked: t("Access blocked", "访问受限"),
    redirect_loop: t("Redirect loop", "循环重定向"),
    http_error: t("Service error", "服务异常"),
    network_error: t("No connection", "连接失败"),
    invalid_domain: t("Invalid address", "地址无效"),
  };
  return (
    <div className="diagnostics">
      <div className="page-head">
        <h1>{t("Network diagnostics", "网络诊断")}</h1>
      </div>
      <section className="panel diagnostic-overview">
        <div>
          <h2>{t("Library connection", "图书服务连接")}</h2>
          <p>
            {t(
              "Test trusted mirrors from this server without sending your account credentials.",
              "从当前服务器检测可用镜像。检测时不会发送账号凭证。",
            )}
          </p>
          <dl>
            <div>
              <dt>{t("Active mirror", "当前镜像")}</dt>
              <dd>{s.domain || t("Automatic", "自动发现")}</dd>
            </div>
            <div>
              <dt>{t("Proxy", "代理")}</dt>
              <dd>
                {s.proxySource === "environment"
                  ? t("Environment", "环境变量")
                  : s.configured.Proxy
                    ? t("Custom", "自定义")
                    : t("System default", "系统默认")}
              </dd>
            </div>
          </dl>
          <Button
            className="min-h-11 min-w-32 disabled:opacity-80"
            disabled={d.isFetching || !!switching}
            onClick={startCheck}
          >
            {d.isFetching ? (
              <LoaderCircle
                className="animate-spin"
                size={16}
                aria-hidden="true"
              />
            ) : (
              <ScanLine size={17} aria-hidden="true" />
            )}
            {d.isFetching
              ? t("Checking…", "检测中…")
              : t("Check mirrors", "检测镜像")}
          </Button>
        </div>
        <Illustration name="network" />
      </section>
      {!d.isFetching && d.error && <p role="alert">{msg(d.error.message)}</p>}
      {rows && (
        <section className="panel probe-list">
          <div className="probe-summary">
            <h2 className="tabular" aria-live="polite" aria-atomic="true">
              {d.isFetching ? (
                rows.length ? (
                  <>
                    {t(
                      `${checked} of ${rows.length} checked`,
                      `已检测 ${checked} / ${rows.length}`,
                    )}
                    <span>
                      {t(`${reachable} available`, `${reachable} 个可用`)}
                    </span>
                  </>
                ) : (
                  t("Loading mirrors…", "正在加载镜像…")
                )
              ) : !rows.length ? (
                t("No mirrors configured", "没有已配置的镜像")
              ) : (
                t(
                  `${reachable} of ${rows.length} reachable`,
                  `${reachable} / ${rows.length} 个镜像可用`,
                )
              )}
            </h2>
            {d.isFetching && rows.length > 0 && (
              <div
                className="probe-progress"
                role="progressbar"
                aria-label={t("Mirror checks", "镜像检测进度")}
                aria-valuenow={checked}
                aria-valuemax={rows.length}
              >
                <div
                  style={{ transform: `scaleX(${checked / rows.length})` }}
                />
              </div>
            )}
          </div>
          {rows.map((c) => {
            const origin = c.final_url;
            const Status = !c.status
              ? CircleDashed
              : origin
                ? Check
                : CircleAlert;
            return (
              <div key={c.domain} className="probe">
                <div>
                  <strong translate="no">{c.domain}</strong>
                  {origin && c.domain !== origin && (
                    <small translate="no"> → {origin}</small>
                  )}
                </div>
                <span
                  className={`probe-status ${!c.status ? "pending" : origin ? "available" : "unavailable"}`}
                >
                  <Status size={15} aria-hidden="true" />
                  {!c.status
                    ? t("Checking…", "检测中…")
                    : origin
                      ? t("Available", "可用")
                      : labels[c.status] || t("Unavailable", "不可用")}
                  {!!c.http_status && (
                    <small className="tabular">{c.http_status}</small>
                  )}
                </span>
                {origin &&
                  (s.options.Domain === origin ? (
                    <span className="probe-active">
                      {t("Active", "当前使用")}
                    </span>
                  ) : (
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={writing || d.isFetching}
                      onClick={() => applyMirror(origin)}
                    >
                      {switching === origin && (
                        <LoaderCircle
                          size={14}
                          className="animate-spin"
                          aria-hidden="true"
                        />
                      )}
                      {t("Use mirror", "启用镜像")}
                    </Button>
                  ))}
              </div>
            );
          })}
          {!d.isFetching && rows.length > 0 && !reachable && (
            <div className="no-mirrors">
              <p>
                {t(
                  "Check the server connection and proxy, then run diagnostics again.",
                  "检查服务器的网络连接与代理后，再次检测镜像。",
                )}
              </p>
              <Link className="more" to="/settings/network">
                {t("Proxy settings", "代理设置")}
              </Link>
            </div>
          )}
        </section>
      )}
    </div>
  );
}
