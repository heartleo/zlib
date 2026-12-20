import { ArrowUpRight, LoaderCircle, Send, Smartphone } from "lucide-react";
import { Link } from "react-router-dom";
import { useT, type Settings } from "../api";
import { Button } from "./ui/button";

export type Destination = "kindle" | "weread";

export function kindleReady(s: Settings) {
  return (
    s.kindleEnv?.ready ?? Boolean(s.options.Kindle.to && s.configured.SMTP)
  );
}

// A destination is either a setup link or a send action. Keep the same
// contract for a book downloaded now and a file already on the server.
export function DeliveryButtons({
  s,
  extension,
  compact,
  busy,
  sending,
  onSend,
  onSetup,
}: {
  s: Settings;
  extension?: string;
  compact?: boolean;
  busy: boolean;
  sending: string;
  onSend: (target: Destination) => void;
  onSetup?: () => void;
}) {
  const t = useT();
  const destinations = [
    {
      target: "kindle",
      icon: Send,
      label: "Kindle",
      setup: t("Set up Kindle", "设置 Kindle"),
      ready: kindleReady(s),
    },
    {
      target: "weread",
      icon: Smartphone,
      label: t("WeRead", "微信读书"),
      setup: t("Connect WeRead", "连接微信读书"),
      ready: s.weRead,
    },
  ] as const;
  const ext = extension?.trim().toLowerCase().replace(/^\./, "");
  const unsupported = destinations.filter(
    ({ target }) => ext && s.deliveryFormats?.[target]?.includes(ext) === false,
  );
  const names = unsupported.map((d) => d.label).join(t(" or ", " 和 "));
  const visible = destinations.filter(
    (d) => !unsupported.includes(d) && (d.ready || !compact),
  );
  return (
    <>
      {visible.map(({ target, icon: Icon, label, setup, ready }) =>
        ready ? (
          <Button
            key={target}
            type="button"
            size="sm"
            variant="outline"
            disabled={busy}
            onClick={() => onSend(target)}
          >
            {sending === target ? (
              <LoaderCircle
                className="animate-spin"
                size={15}
                aria-hidden="true"
              />
            ) : (
              <Icon size={15} aria-hidden="true" />
            )}
            {label}
          </Button>
        ) : (
          <Button
            key={target}
            size="sm"
            variant="ghost"
            className="setup-link"
            asChild
          >
            <Link
              to={"/settings/" + target}
              state={{ fromBook: true }}
              onClick={onSetup}
            >
              {setup}
              <ArrowUpRight size={14} aria-hidden="true" />
            </Link>
          </Button>
        ),
      )}
      {!compact && unsupported.length > 0 && (
        <small className="format-warning">
          {t(
            `${ext?.toUpperCase()} is not supported by ${names}.`,
            `${names} 不支持 ${ext?.toUpperCase()} 格式。`,
          )}
        </small>
      )}
    </>
  );
}
