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

export interface QuietHours {
  enabled: boolean;
  start: string;
  end: string;
  timezone: string;
}

export interface Preferences {
  theme: ThemePref;
  density: Density;
  time_range: string;
  quiet_hours: QuietHours;
  dashboard: { cards: CardPlacement[] };
}

export type PreferencesPatch = Partial<
  Omit<Preferences, "dashboard"> & { dashboard: { cards: CardPlacement[] } }
>;

/** Mirrors the default layout of the server (the Customize artboard). */
export const DEFAULT_CARDS: CardPlacement[] = [
  { id: "speed", width: "s", hidden: false },
  { id: "remaining", width: "s", hidden: false },
  { id: "connections", width: "s", hidden: false },
  { id: "throughput", width: "m", hidden: false },
  { id: "servers", width: "s", hidden: false },
  { id: "queue", width: "l", hidden: false },
  { id: "postprocessing", width: "s", hidden: false },
  { id: "recent", width: "s", hidden: false },
  { id: "storage", width: "s", hidden: false },
];

export const DEFAULT_PREFS: Preferences = {
  theme: "system",
  density: "comfortable",
  time_range: "1h",
  quiet_hours: { enabled: false, start: "22:00", end: "07:00", timezone: "" },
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
    quiet_hours: d.quiet_hours ?? p.quiet_hours,
    dashboard: d.dashboard ?? p.dashboard,
  };
}

/** The state behind PrefsContext; the shell calls it once. */
export function usePrefsState(): PrefsValue {
  const [prefs, setPrefs] = useState<Preferences>(DEFAULT_PREFS);
  const [loaded, setLoaded] = useState(false);
  const current = useRef(prefs);
  current.current = prefs;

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
