import { ArrowUpRight, LoaderCircle, Send, Smartphone } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router-dom";
import { api, toast, useT, type Settings } from "../api";
import { devicesForEditing } from "./KindleDevices";
import { KindlePicker } from "./KindlePicker";
import { Button } from "./ui/button";

export type Delivery =
  { target: "kindle"; device_ids: string[] } | { target: "weread" };

type DeliveryResult =
  | true
  | {
      partial: true;
      accepted: string[];
      rejected: string[];
    };

export function useDelivery() {
  const t = useT();
  return async (
    source: { path: string } | { download: string },
    delivery: Delivery,
  ) => {
    const result =
      "path" in source
        ? await api<DeliveryResult>("files/deliver", {
            path: source.path,
            ...delivery,
          })
        : await api<DeliveryResult>(source.download, delivery);
    if (result !== true && result.partial) {
      const report = t(
        `Mail server accepted ${result.accepted.join(", ")}. Rejected ${result.rejected.join(", ")}.`,
        `邮件服务器已接受 ${result.accepted.join("、")}，拒绝了 ${result.rejected.join("、")}。`,
      );
      toast(report, true);
      return report;
    }
    toast(
      delivery.target === "kindle"
        ? t(
            "Mail server accepted the Kindle message",
            "邮件服务器已接受 Kindle 邮件",
          )
        : t("Imported to WeRead", "已导入微信读书"),
    );
  };
}

export function kindleReady(s: Settings) {
  return (
    s.kindleEnv?.ready ??
    Boolean(devicesForEditing(s.options.Kindle).length && s.configured.SMTP)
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
  onSend: (delivery: Delivery) => void;
  onSetup?: () => void;
}) {
  const t = useT();
  const [choosing, setChoosing] = useState(false);
  const devices = devicesForEditing(s.options.Kindle);
  function start(target: Delivery["target"]) {
    if (target !== "kindle") onSend({ target });
    else if (devices.length === 1)
      onSend({ target, device_ids: [devices[0].id] });
    else if (devices.length > 1) setChoosing(true);
  }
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
            onClick={() => start(target)}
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
      {choosing && devices.length > 1 && (
        <KindlePicker
          devices={devices}
          onClose={() => setChoosing(false)}
          onSend={(device_ids) => {
            setChoosing(false);
            onSend({ target: "kindle", device_ids });
          }}
        />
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
