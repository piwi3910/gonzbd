import { useEffect, useRef } from "react";
import { Kbd, Modal } from "../ds/index.ts";
import { navigate, type Route } from "../router.ts";

// The shortcuts of Shortcuts.dc.html that the app implements; a row on this
// sheet must work. The rows of the "Queue and history" group that only the
// queue has (pause, move, remove) say so.

export interface ShortcutRow {
  label: string;
  keys: string[];
}

export const SHORTCUT_GROUPS: { title: string; rows: ShortcutRow[] }[] = [
  {
    title: "Anywhere",
    rows: [
      { label: "Command palette", keys: ["⌘", "K"] },
      { label: "Add NZB", keys: ["N"] },
      { label: "Pause or resume all", keys: ["P"] },
      { label: "Pause 15 min, 1 h, 3 h", keys: ["P", "1", "P", "2", "P", "3"] },
      { label: "This sheet", keys: ["?"] },
      { label: "Light or dark theme", keys: ["T"] },
    ],
  },
  {
    title: "Queue and history",
    rows: [
      { label: "Next or previous row", keys: ["J", "K"] },
      { label: "Select row", keys: ["X"] },
      { label: "Open details of the row", keys: ["Space"] },
      { label: "Select a range", keys: ["Shift", "click"] },
      { label: "Select all shown", keys: ["⌘", "A"] },
      { label: "Queue: pause or resume selected", keys: ["Space"] },
      { label: "Move selected up or down", keys: ["⌥", "↑", "⌥", "↓"] },
      { label: "Move selected to top", keys: ["⌘", "↑"] },
      { label: "Remove selected, asks first", keys: ["⌫"] },
      { label: "Open job", keys: ["Enter"] },
    ],
  },
  {
    title: "Go to",
    rows: [
      { label: "Dashboard", keys: ["G", "D"] },
      { label: "Queue", keys: ["G", "Q"] },
      { label: "History", keys: ["G", "H"] },
      { label: "Servers", keys: ["G", "S"] },
      { label: "Settings", keys: ["G", ","] },
    ],
  },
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
      title="Keyboard shortcuts"
      description="Shortcuts never fire while you type in a field"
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
  d: "dashboard",
  q: "queue",
  h: "history",
  s: "servers",
  ",": "settings",
};

export interface ShortcutHandlers {
  openPalette: () => void;
  addNzb: () => void;
  togglePause: () => void;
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
