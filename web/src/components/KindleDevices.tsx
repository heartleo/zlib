import { Plus, Trash2 } from "lucide-react";
import { useT, type KindleDevice, type Options } from "../api";
import { Button } from "./ui/button";

function newDeviceID() {
  // A browser visiting a LAN address over HTTP may lack randomUUID.
  return (
    crypto.randomUUID?.() ??
    Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
      byte.toString(16).padStart(2, "0"),
    ).join("")
  );
}

export function devicesForEditing(k: Options["Kindle"]): KindleDevice[] {
  if (k.devices?.length) return k.devices;
  return k.to.trim()
    ? [{ id: "legacy", name: "Kindle", email: k.to.trim(), default: true }]
    : [];
}

export function deviceError(
  devices: KindleDevice[],
  limit: number,
  t: ReturnType<typeof useT>,
) {
  if (devices.length > limit)
    return t(
      `Keep up to ${limit} Kindle devices.`,
      `最多可添加 ${limit} 台 Kindle 设备。`,
    );
  if (devices.length && !devices.some((d) => d.default))
    return t("Select at least one default device.", "请至少选择一台默认设备。");
  const names = new Set<string>();
  const emails = new Set<string>();
  for (const device of devices) {
    const name = device.name.trim();
    const email = device.email.trim().toLowerCase();
    if (
      !name ||
      [...name].length > 64 ||
      /[\p{Cc}\p{Bidi_Control}\u2028\u2029]/u.test(name)
    )
      return t(
        "Use 1–64 printable characters per device name.",
        "设备名称需包含 1 至 64 个可显示字符。",
      );
    if (names.has(name.toLowerCase()))
      return t("Use a different name for each device.", "设备名称不能重复。");
    if (emails.has(email) && email)
      return t("Use a different email for each device.", "设备邮箱不能重复。");
    names.add(name.toLowerCase());
    emails.add(email);
  }
  return "";
}

export function KindleDevices({
  devices,
  limit,
  configured,
  onChange,
}: {
  devices: KindleDevice[];
  limit: number;
  configured: boolean;
  onChange: (devices: KindleDevice[]) => void;
}) {
  const t = useT();
  const canRemove = !configured || devices.length > 1;
  function update(device: KindleDevice, changes: Partial<KindleDevice>) {
    onChange(
      devices.map((d) => (d.id === device.id ? { ...d, ...changes } : d)),
    );
  }
  return (
    <fieldset className="grid min-w-0 gap-3 border-b border-[var(--line)] pb-4">
      <legend className="mb-1 font-semibold">
        {t("Kindle devices", "Kindle 设备")}
        <small className="ml-2 tabular">
          {devices.length} / {limit}
        </small>
      </legend>
      <small>
        {t(
          "Default devices are preselected when you send a book.",
          "发送图书时会预先选中默认设备。",
        )}
      </small>
      {devices.map((device, index) => (
        <fieldset
          key={device.id}
          className="min-w-0 border-t border-[var(--line)] pt-3"
        >
          <legend className="sr-only">
            {t(`Device ${index + 1}`, `设备 ${index + 1}`)}
          </legend>
          <div className="setting-pair">
            <label>
              {t("Device name", "设备名称")}
              <input
                required
                autoComplete="off"
                value={device.name}
                onChange={(e) => update(device, { name: e.target.value })}
              />
            </label>
            <label>
              {t("Kindle email", "Kindle 邮箱")}
              <input
                required
                autoComplete="off"
                type="email"
                spellCheck={false}
                maxLength={254}
                value={device.email}
                onChange={(e) => update(device, { email: e.target.value })}
              />
            </label>
          </div>
          <div className="mt-1 flex items-center justify-between gap-2">
            <label className="check">
              <input
                type="checkbox"
                checked={device.default}
                onChange={(e) => update(device, { default: e.target.checked })}
              />
              {t("Default device", "默认设备")}
            </label>
            {canRemove && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={() =>
                  onChange(devices.filter((d) => d.id !== device.id))
                }
              >
                <Trash2 size={15} aria-hidden="true" />
                {t("Remove", "移除")}
              </Button>
            )}
          </div>
        </fieldset>
      ))}
      <Button
        type="button"
        variant="outline"
        className="justify-self-start"
        disabled={devices.length >= limit}
        onClick={() =>
          onChange([
            ...devices,
            {
              id: newDeviceID(),
              name: "",
              email: "",
              default: !devices.length,
            },
          ])
        }
      >
        <Plus size={16} aria-hidden="true" />
        {t("Add device", "添加设备")}
      </Button>
    </fieldset>
  );
}
