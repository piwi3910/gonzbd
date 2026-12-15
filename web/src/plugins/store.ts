import { isUserRole, useSession } from "../auth/session.ts";
import { useEffect, useSyncExternalStore } from "react";
import { api } from "../api/client.ts";
import type { PluginInfo } from "./model.ts";

// The plugin list, shared by the sidebar, the panels, the pages and the settings (GONZBD-198). One request
// serves them all; it is repeated when a plugin is switched on or off (refreshPlugins), when the window
// regains focus, and at most every 30 seconds while something shows it.

interface State {
  list: PluginInfo[];
  loaded: boolean;
}

let state: State = { list: [], loaded: false };
let at = 0;
let inflight: Promise<void> | null = null;
const listeners = new Set<() => void>();

const set = (next: State) => {
  state = next;
  listeners.forEach((l) => l());
};

/** Loads the list again. A failure (an older server, a viewer without the call) leaves the list as it was. */
export function refreshPlugins(): Promise<void> {
  if (inflight) return inflight;
  inflight = api<{ plugins: PluginInfo[] }>("/api/v1/plugins")
    .then(
      (r) => {
        const list = Array.isArray(r?.plugins) ? r.plugins : [];
        at = Date.now();
        if (
          !state.loaded ||
          JSON.stringify(list) !== JSON.stringify(state.list)
        )
          set({ list, loaded: true });
      },
      () => {
        at = Date.now();
        if (!state.loaded) set({ list: [], loaded: true });
      },
    )
    .finally(() => {
      inflight = null;
    });
  return inflight;
}

/** The list as it is now, without loading it. */
export const pluginsSnapshot = (): PluginInfo[] => state.list;

/** Test seam: forgets what was loaded. */
export function resetPlugins(): void {
  state = { list: [], loaded: false };
  at = 0;
  inflight = null;
  listeners.clear();
}

const subscribe = (l: () => void) => {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
};

/** The plugins, and a redraw when they change. The first user of the list loads it. */
export function usePlugins(): { plugins: PluginInfo[]; loaded: boolean } {
  const s = useSyncExternalStore(subscribe, () => state);
  // An account of the user role has no plugins to see (GONZBD-ADR-20): the server refuses the list.
  const limited = isUserRole(useSession());
  useEffect(() => {
    if (limited) return;
    if (!state.loaded || Date.now() - at > 30_000) void refreshPlugins();
    const on = () => void refreshPlugins();
    window.addEventListener("focus", on);
    window.addEventListener("gonzbd:plugins-changed", on);
    return () => {
      window.removeEventListener("focus", on);
      window.removeEventListener("gonzbd:plugins-changed", on);
    };
  }, [limited]);
  return { plugins: s.list, loaded: s.loaded };
}

/** Tells the interface the set of plugins changed (the manager calls it after enabling, disabling, installing). */
export const pluginsChanged = (): void => {
  window.dispatchEvent(new Event("gonzbd:plugins-changed"));
};
