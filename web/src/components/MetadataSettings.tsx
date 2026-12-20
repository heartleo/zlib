import { useState, type FormEvent, type ReactNode } from "react";
import { LoaderCircle } from "lucide-react";
import { api, handle, msg, refresh, toast, useAPI, useT } from "../api";
import { parseCsvList } from "../lib/catalog";
import { useDraft } from "./DraftGuard";
import { Button } from "./ui/button";

type Metadata = {
  sources?: string;
  results?: string;
  google: boolean;
  weread: boolean;
};

export function SettingsActions({
  saving,
  dirty,
  invalid,
}: {
  saving: boolean;
  dirty: boolean;
  invalid?: boolean;
}) {
  useDraft(dirty);
  const t = useT();
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        type="submit"
        disabled={saving || invalid}
        variant={dirty ? "default" : "outline"}
        className="min-w-24"
      >
        {saving && (
          <LoaderCircle className="animate-spin" size={16} aria-hidden="true" />
        )}
        {saving ? t("Saving…", "正在保存…") : t("Save", "保存")}
      </Button>
      {dirty && (
        <Button type="reset" variant="ghost" disabled={saving} className="px-3">
          {t("Discard changes", "撤销更改")}
        </Button>
      )}
      <small role="status" className="sm:ml-auto">
        {dirty && !saving && t("Unsaved changes", "有未保存的更改")}
      </small>
    </div>
  );
}

function MetadataForm({
  field,
  children,
  onReset,
}: {
  field: keyof Metadata;
  children: ReactNode;
  onReset?: () => void;
}) {
  const t = useT();
  const [saving, setSaving] = useState(false);
  const [dirty, setDirty] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const values = new FormData(form);
    const secret = field === "google" || field === "weread";
    const value = values.has("clear")
      ? ""
      : values.getAll(field).join(",").trim();
    if (secret && !value && !values.has("clear")) return;
    setSaving(true);
    try {
      await api("metadata", { key: field, value }, "PUT");
      if (secret) form.reset();
      await refresh();
      // A local or process override can keep the effective value unchanged.
      if (!secret) form.reset();
      toast(t("Saved", "已保存"));
    } catch (err) {
      handle(err);
    } finally {
      setSaving(false);
    }
  }

  return (
    <form
      className="grid min-w-0 gap-3 border-t border-line pt-4"
      onSubmit={submit}
      onChange={(event) => {
        // Compare with the same defaults that a native form reset restores.
        setDirty(
          Array.from(event.currentTarget.elements).some((control) => {
            if (control instanceof HTMLSelectElement)
              return !control.selectedOptions[0]?.defaultSelected;
            if (!(control instanceof HTMLInputElement)) return false;
            return control.type === "checkbox"
              ? control.checked !== control.defaultChecked
              : control.value !== control.defaultValue;
          }),
        );
      }}
      onReset={() => {
        setDirty(false);
        onReset?.();
      }}
    >
      <fieldset disabled={saving} className="grid min-w-0 gap-2">
        {children}
      </fieldset>
      <SettingsActions saving={saving} dirty={dirty} />
    </form>
  );
}

function KeyForm({
  field,
  configured,
}: {
  field: "google" | "weread";
  configured: boolean;
}) {
  const t = useT();
  const [clear, setClear] = useState(false);
  const google = field === "google";
  const min = google ? 20 : 8;
  return (
    <MetadataForm field={field} onReset={() => setClear(false)}>
      <label>
        {google
          ? t("Google Books API key", "Google Books API 密钥")
          : t("WeRead API key", "微信读书 API 密钥")}
        <input
          type="password"
          name={field}
          autoComplete="off"
          spellCheck={false}
          disabled={clear}
          required={!clear}
          minLength={min}
          pattern={`[A-Za-z0-9_\\-]{${min},128}`}
          aria-describedby={`${field}-hint`}
          placeholder={
            configured
              ? t("Configured", "已配置")
              : t("Not configured", "尚未配置")
          }
        />
      </label>
      <small id={`${field}-hint`}>
        {t(
          `${min}–128 letters, digits, hyphens or underscores.`,
          `${min}–128 位，仅限英文字母、数字、连字符和下划线。`,
        )}
      </small>
      {configured && (
        <label className="check min-h-10">
          <input
            type="checkbox"
            name="clear"
            checked={clear}
            onChange={(e) => setClear(e.target.checked)}
          />
          {t("Clear saved value", "清除已保存的值")}
        </label>
      )}
    </MetadataForm>
  );
}

export function MetadataSettings() {
  const t = useT();
  const { data, error } = useAPI<Metadata>("metadata");
  if (error) return <p role="alert">{msg(error.message)}</p>;
  if (!data)
    return <LoaderCircle className="animate-spin" aria-hidden="true" />;

  const selected = parseCsvList(data.sources || "");
  // FormData submits checked sources in the order enforced by NormalizeSourceList.
  const sources = [
    ["openlibrary", "Open Library"],
    ["google", "Google Books"],
    ["goodreads", "Goodreads"],
    ["douban", t("Douban", "豆瓣")],
    ["weread", t("WeRead", "微信读书")],
  ];
  return (
    <div className="panel stack">
      <p>
        {t(
          "Save each section separately. Changes apply the next time you start the CLI or TUI. Environment variables take precedence.",
          "各项单独保存，下次启动 CLI 或 TUI 时生效。环境变量优先。",
        )}
      </p>
      <MetadataForm field="sources" key={data.sources}>
        <div
          role="group"
          aria-labelledby="metadata-sources"
          aria-describedby="metadata-auto"
        >
          <h3 id="metadata-sources">{t("Sources in order", "来源顺序")}</h3>
          <small id="metadata-auto">
            {t(
              "Leave all unchecked to choose sources by book language.",
              "全部不勾选时，按图书语言自动选择来源。",
            )}
          </small>
          <div className="mt-2 grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            {sources.map(([value, label]) => {
              const checked = selected.includes(value);
              const needsKey = value === "weread" && !data.weread;
              return (
                <label className="check min-h-10" key={value}>
                  <input
                    type="checkbox"
                    name="sources"
                    value={value}
                    defaultChecked={checked}
                    disabled={needsKey && !checked}
                    aria-describedby={
                      needsKey ? "weread-key-needed" : undefined
                    }
                  />
                  {label}
                </label>
              );
            })}
          </div>
          {!data.weread && (
            <small id="weread-key-needed">
              {t(
                "Add a WeRead API key below to use WeRead.",
                "请先在下方配置微信读书 API 密钥，再启用该来源。",
              )}
            </small>
          )}
        </div>
      </MetadataForm>
      <MetadataForm field="results" key={data.results}>
        <label>
          {t("Result limit", "结果数量")}
          <select
            name="results"
            autoComplete="off"
            defaultValue={data.results ? Number(data.results) : ""}
          >
            <option value="">{t("Default (10)", "默认（10）")}</option>
            {Array.from({ length: 50 }, (_, i) => (
              <option key={i + 1} value={i + 1}>
                {i + 1}
              </option>
            ))}
          </select>
        </label>
      </MetadataForm>
      <KeyForm field="google" configured={data.google} />
      <KeyForm field="weread" configured={data.weread} />
    </div>
  );
}
