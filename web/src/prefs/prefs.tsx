import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { api } from "../api/client.ts";
import { setSpeedMode } from "../format.ts";
import { AUTO, setLanguagePref } from "../i18n/index.ts";
import type { SpeedMode } from "../settings/units.ts";

// Interface preferences (GET/PUT /api/v1/me/preferences): theme, density,
// default time range, quiet hours and the dashboard cards (GONZBD-140).

export type ThemePref = "system" | "light" | "dark";
export type Density = "comfortable" | "compact";
export type CardWidth = "s" | "m" | "l";

export interface CardPlacement {
  id: string;
  width: CardWidth;
  hidden: boolean;
}

export interface Preferences {
  theme: ThemePref;
  density: Density;
  /** How speeds are shown and typed; the API itself stays bytes per second. */
  speed_units: SpeedMode;
  /** "auto" follows the browser; else a language code the interface has ("en", "nl"). */
  language: string;
  time_range: string;
  /** CPU and memory next to the speed in the top bar. */
  show_resources: boolean;
  /** The file tree of a torrent in the Add download dialog (GONZBD-250); off takes every file. */
  show_torrent_files: boolean;
  /** version is the layout version the server keeps (read only); a save sends cards. */
  dashboard: { cards: CardPlacement[]; version?: number };
}

export type PreferencesPatch = Partial<
  Omit<Preferences, "dashboard"> & { dashboard: { cards: CardPlacement[] } }
>;

/** Mirrors the default layout of the server (the Customize artboard). */
export const DEFAULT_CARDS: CardPlacement[] = [
  { id: "speed", width: "s", hidden: false },
  { id: "remaining", width: "s", hidden: false },
  { id: "downloads", width: "s", hidden: false },
  { id: "throughput", width: "m", hidden: false },
  { id: "storage", width: "s", hidden: false },
  { id: "protocol-volume", width: "m", hidden: false },
  { id: "postprocessing", width: "s", hidden: false },
  { id: "queue", width: "l", hidden: false },
  { id: "recent", width: "s", hidden: false },
  { id: "connections", width: "s", hidden: false },
  { id: "servers", width: "s", hidden: false },
  { id: "server-volume", width: "m", hidden: false },
  { id: "torrent-peers", width: "s", hidden: false },
  { id: "torrent-upload", width: "s", hidden: false },
  { id: "torrent-ratio", width: "s", hidden: false },
  { id: "torrent-seeding", width: "s", hidden: false },
  { id: "debrid-conversions", width: "s", hidden: false },
  { id: "debrid-usage", width: "s", hidden: false },
  { id: "web-transfers", width: "s", hidden: false },
  { id: "web-sources", width: "s", hidden: false },
];

export const DEFAULT_PREFS: Preferences = {
  theme: "system",
  density: "comfortable",
  speed_units: "bytes",
  language: AUTO,
  time_range: "1h",
  show_resources: true,
  show_torrent_files: true,
  dashboard: { cards: DEFAULT_CARDS },
};

export interface PrefsValue {
  prefs: Preferences;
  /** True once the server answered, so the values are the user's and not the defaults. */
  loaded: boolean;
  /** Applies the patch at once and stores it; rejects, after undoing it, when the server refuses. */
  save: (patch: PreferencesPatch) => Promise<void>;
}

export const PrefsContext = createContext<PrefsValue>({
  prefs: DEFAULT_PREFS,
  loaded: false,
  save: () => Promise.resolve(),
});

export const usePrefs = (): PrefsValue => useContext(PrefsContext);

function merge(p: Preferences, d: PreferencesPatch): Preferences {
  return {
    ...p,
    ...d,
    dashboard: d.dashboard ?? p.dashboard,
  };
}

/** The state behind PrefsContext; the shell calls it once. */
export function usePrefsState(): PrefsValue {
  const [prefs, setPrefs] = useState<Preferences>(DEFAULT_PREFS);
  const [loaded, setLoaded] = useState(false);
  const current = useRef(prefs);
  current.current = prefs;
  // Every speed on screen follows the preference, at once and without a reload.
  useEffect(() => setSpeedMode(prefs.speed_units), [prefs.speed_units]);
  // The interface language follows the preference once the server has given
  // the user's own; until then the language cached on this device stands.
  useEffect(() => {
    if (loaded) void setLanguagePref(prefs.language);
  }, [loaded, prefs.language]);

  useEffect(() => {
    let alive = true;
    api<Preferences>("/api/v1/me/preferences").then(
      (p) => {
        if (!alive) return;
        setPrefs(merge(DEFAULT_PREFS, p));
        setLoaded(true);
      },
      // The defaults stand when the server cannot answer; nothing is applied from them.
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);

  const save = useCallback(async (patch: PreferencesPatch) => {
    const before = current.current;
    setPrefs(merge(before, patch));
    try {
      const saved = await api<Preferences>("/api/v1/me/preferences", {
        method: "PUT",
        body: patch,
      });
      setPrefs(merge(DEFAULT_PREFS, saved));
    } catch (e) {
      setPrefs(before);
      throw e;
    }
  }, []);

  return useMemo(() => ({ prefs, loaded, save }), [prefs, loaded, save]);
}
