import { useEffect, useRef } from "react";
import { Kbd, Modal } from "../ds/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";
import { navigate, type Route, type RouteKey } from "../router.ts";

type ShortcutKey = Extract<MessageKey, `shell.shortcuts.${string}`> | RouteKey;

// The shortcuts of Shortcuts.dc.html that the app implements; a row on this
// sheet must work. The rows of the "Queue and history" group that only the
// queue has (pause, move, remove) say so.

export interface ShortcutRow {
  label: string;
  keys: string[];
}

/** A sheet group whose title and row labels are looked up when read, so they follow the language. */
function group(
  title: ShortcutKey,
  rows: [label: ShortcutKey, keys: () => string[]][],
): { title: string; rows: ShortcutRow[] } {
  return {
    get title() {
      return t(title);
    },
    get rows() {
      return rows.map(([label, keys]) => ({ label: t(label), keys: keys() }));
    },
  };
}
const k =
  (...keys: string[]) =>
  () =>
    keys;

export const SHORTCUT_GROUPS: { title: string; rows: ShortcutRow[] }[] = [
  group("shell.shortcuts.groupAnywhere", [
    ["shell.shortcuts.palette", k("⌘", "K")],
    ["shell.shortcuts.addNzb", k("N")],
    ["shell.shortcuts.pauseResume", k("P")],
    ["shell.shortcuts.pauseTorrents", k("Shift", "P")],
    ["shell.shortcuts.pausePresets", k("P", "1", "P", "2", "P", "3")],
    ["shell.shortcuts.thisSheet", k("?")],
    ["shell.shortcuts.theme", k("T")],
  ]),
  group("shell.shortcuts.groupLists", [
    ["shell.shortcuts.nextRow", k("J", "K")],
    ["shell.shortcuts.selectRow", k("X")],
    ["shell.shortcuts.openDetails", k("Space")],
    [
      "shell.shortcuts.selectRange",
      () => ["Shift", t("shell.shortcuts.click")],
    ],
    ["shell.shortcuts.selectAll", k("⌘", "A")],
    ["shell.shortcuts.queuePause", k("Space")],
    ["shell.shortcuts.move", k("⌥", "↑", "⌥", "↓")],
    ["shell.shortcuts.moveTop", k("⌘", "↑")],
    ["shell.shortcuts.remove", k("⌫")],
    ["shell.shortcuts.openJob", k("Enter")],
  ]),
  group("shell.shortcuts.groupGoTo", [
    ["app.route.dashboard", k("G", "O")],
    ["app.route.queue", k("G", "D")],
    ["app.route.history", k("G", "H")],
    ["app.route.search", k("G", "F")],
    ["app.route.sources", k("G", "S")],
    ["app.route.settings", k("G", ",")],
  ]),
];

export function ShortcutsDialog({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  return (
    <Modal
      open={open}
      title={t("shell.shortcuts.title")}
      description={t("shell.shortcuts.description")}
      onClose={onClose}
      width={920}
    >
      <div className="gz-shortcuts">
        {SHORTCUT_GROUPS.map((g) => (
          <div key={g.title} className="gz-shortcuts__col">
            <span className="az-eyebrow">{g.title}</span>
            {g.rows.map((r) => (
              <div key={r.label} className="gz-row">
                <span className="gz-shortcuts__label">{r.label}</span>
                <span className="gz-shortcuts__keys">
                  {r.keys.map((k, i) => (
                    <Kbd key={i}>{k}</Kbd>
                  ))}
                </span>
              </div>
            ))}
          </div>
        ))}
      </div>
    </Modal>
  );
}

const GO: Record<string, Route> = {
  o: "dashboard",
  d: "queue",
  q: "queue", // the old key, kept as an alias
  h: "history",
  f: "search",
  s: "sources",
  ",": "settings",
};

export interface ShortcutHandlers {
  openPalette: () => void;
  addNzb: () => void;
  togglePause: () => void;
  /** Pause or resume the torrents only (Shift P). */
  toggleTorrents: () => void;
  /** Pause downloads for this many minutes. */
  pauseFor: (minutes: number) => void;
  toggleTheme: () => void;
  showShortcuts: () => void;
  /** True while a dialog is open; plain shortcuts are then ignored. */
  blocked: boolean;
}

const typing = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  if (!el?.tagName) return false;
  return (
    el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName)
  );
};

/** Window-level shortcuts. None fire while the user types in a field. */
export function useShortcuts(h: ShortcutHandlers) {
  const ref = useRef(h);
  useEffect(() => {
    ref.current = h;
  });
  useEffect(() => {
    let goAt = 0;
    let pAt = 0;
    const on = (e: KeyboardEvent) => {
      const cur = ref.current;
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault(); // the browser would focus its own search box
        cur.openPalette();
        return;
      }
      if (e.metaKey || e.ctrlKey || e.altKey || typing(e.target) || cur.blocked)
        return;
      const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;
      if (goAt && Date.now() - goAt < 1200 && GO[key]) {
        goAt = 0;
        e.preventDefault();
        navigate(GO[key]);
        return;
      }
      goAt = 0;
      // "P 1", "P 2", "P 3": pause for 15 min, 1 h, 3 h right after P.
      const preset = ["1", "2", "3"].indexOf(key);
      if (pAt && Date.now() - pAt < 1200 && preset >= 0) {
        pAt = 0;
        e.preventDefault();
        cur.pauseFor([15, 60, 180][preset]!);
        return;
      }
      pAt = 0;
      switch (key) {
        case "g":
          goAt = Date.now();
          break;
        case "n":
          e.preventDefault();
          cur.addNzb();
          break;
        case "p":
          if (e.shiftKey) {
            cur.toggleTorrents();
            break;
          }
          pAt = Date.now();
          cur.togglePause();
          break;
        case "t":
          cur.toggleTheme();
          break;
        case "?":
          e.preventDefault();
          cur.showShortcuts();
          break;
      }
    };
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, []);
}
