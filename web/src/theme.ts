import { useCallback, useEffect, useState } from "react";

export type Theme = "light" | "dark";

const KEY = "gonzbd.theme";

function stored(): Theme | null {
  try {
    const v = window.localStorage.getItem(KEY);
    return v === "light" || v === "dark" ? v : null;
  } catch {
    return null; // storage can be blocked; the system preference still applies
  }
}

const systemTheme = (): Theme =>
  window.matchMedia?.("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";

/**
 * Puts the theme on <html> before the first paint: the saved choice, else the
 * OS preference. The design tokens key off data-theme, so it is always set.
 */
export function applyStoredTheme(): void {
  document.documentElement.dataset.theme = stored() ?? systemTheme();
}

export function useTheme(): { theme: Theme; toggle: () => void } {
  const [theme, setTheme] = useState<Theme>(() => stored() ?? systemTheme());

  // Follow the OS while the user has not chosen.
  useEffect(() => {
    const mq = window.matchMedia?.("(prefers-color-scheme: dark)");
    if (!mq) return;
    const on = () => {
      if (!stored()) {
        const t = systemTheme();
        document.documentElement.dataset.theme = t;
        setTheme(t);
      }
    };
    mq.addEventListener("change", on);
    return () => mq.removeEventListener("change", on);
  }, []);

  const toggle = useCallback(() => {
    const next: Theme = theme === "dark" ? "light" : "dark";
    try {
      window.localStorage.setItem(KEY, next);
    } catch {
      // not persisted; the choice still applies to this page view
    }
    document.documentElement.dataset.theme = next;
    setTheme(next);
  }, [theme]);

  return { theme, toggle };
}
