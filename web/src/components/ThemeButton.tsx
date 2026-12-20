import { useSyncExternalStore } from "react";
import { Moon, Sun } from "lucide-react";
import { api, client, handle, ui, useT, type Settings } from "../api";
import { Button } from "./ui/button";

const system = matchMedia("(prefers-color-scheme: dark)");
function subscribe(notify: () => void) {
  system.addEventListener("change", notify);
  return () => system.removeEventListener("change", notify);
}

export function ThemeButton({ signedIn = false }: { signedIn?: boolean }) {
  const t = useT();
  const preferredDark = useSyncExternalStore(subscribe, () => system.matches);
  const theme = ui((state) => state.previewTheme ?? state.theme);
  const busy = ui((state) => state.writingPreferences);
  const dark = theme === "dark" || (theme === "system" && preferredDark);
  const Icon = dark ? Sun : Moon;
  const label = dark
    ? t("Switch to light mode", "切换到浅色模式")
    : t("Switch to dark mode", "切换到深色模式");

  async function toggle() {
    const next = dark ? "light" : "dark";
    if (!signedIn) {
      ui.setState({ theme: next });
      return;
    }
    const { previewTheme, writingPreferences } = ui.getState();
    if (writingPreferences) return;
    ui.setState({ previewTheme: next, writingPreferences: true });
    try {
      await api("settings/theme", { Theme: next }, "PATCH");
      client.setQueryData<Settings>(
        ["settings"],
        (prev) =>
          prev && { ...prev, options: { ...prev.options, Theme: next } },
      );
      ui.setState({ theme: next, previewTheme: undefined });
    } catch (error) {
      ui.setState({ previewTheme });
      handle(error);
    } finally {
      ui.setState({ writingPreferences: false });
    }
  }

  return (
    <Button
      className="theme-toggle"
      variant="ghost"
      size="icon"
      type="button"
      aria-label={label}
      title={label}
      disabled={busy}
      onClick={toggle}
    >
      <Icon size={19} aria-hidden="true" />
    </Button>
  );
}
