import { useCallback, useEffect, useRef, useState } from "react";
import type { ThemePref } from "./prefs/prefs.tsx";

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

/** The localStorage copy of the saved theme, so the next page load paints it at once. */
function cache(t: Theme | null): void {
  try {
    if (t) window.localStorage.setItem(KEY, t);
    else window.localStorage.removeItem(KEY);
  } catch {
    // not persisted; the choice still applies to this page view
  }
}

/** Forgets the choice cached on this device, so "system" follows the OS again. */
export function clearStoredTheme(): void {
  cache(null);
}

const systemTheme = (): Theme =>
  window.matchMedia?.("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";

/**
 * Puts the theme on <html> before the first paint: the cached choice, else the
 * OS preference. The design tokens key off data-theme, so it is always set.
 */
export function applyStoredTheme(): void {
  document.documentElement.dataset.theme = stored() ?? systemTheme();
}

/** Sets the density the stylesheets key off (data-density on <html>). */
export function applyDensity(d: "comfortable" | "compact"): void {
  document.documentElement.dataset.density = d;
}

/**
 * The theme and its toggle. pref is the theme of the user's preferences once
 * they are loaded (undefined until then): "light" or "dark" wins and is cached
 * in localStorage; "system" follows the OS. A choice made on this device before
 * preferences existed is handed to onChoose so it is saved there. onChoose also
 * runs when the user toggles.
 */
export function useTheme(
  pref?: ThemePref,
  onChoose?: (t: Theme) => void,
): { theme: Theme; toggle: () => void } {
  const [theme, setTheme] = useState<Theme>(() => stored() ?? systemTheme());
  const choose = useRef(onChoose);
  choose.current = onChoose;

  useEffect(() => {
    if (pref === undefined) return;
    if (pref === "system") {
      const local = stored();
      if (local) {
        choose.current?.(local); // kept on the server from now on
        return;
      }
      const t = systemTheme();
      document.documentElement.dataset.theme = t;
      setTheme(t);
      return;
    }
    cache(pref);
    document.documentElement.dataset.theme = pref;
    setTheme(pref);
  }, [pref]);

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
    cache(next);
    document.documentElement.dataset.theme = next;
    setTheme(next);
    choose.current?.(next);
  }, [theme]);

  return { theme, toggle };
}
