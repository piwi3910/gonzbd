import { useEffect, useRef } from "react";

/** A field the user types into: row shortcuts never fire there. */
const isTextField = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  if (!el?.tagName) return false;
  return (
    el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName)
  );
};

/** A control that Space or Enter already activates. */
const isActivatable = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  return !!el?.tagName && ["BUTTON", "A", "SUMMARY"].includes(el.tagName);
};

/** The id one step from `cursor` in `ids`; the first row when there is no cursor yet. */
export function stepCursor(
  ids: readonly string[],
  cursor: string | null,
  step: 1 | -1,
): string | null {
  if (ids.length === 0) return null;
  const at = cursor === null ? -1 : ids.indexOf(cursor);
  if (at < 0) return ids[0]!;
  return ids[Math.min(ids.length - 1, Math.max(0, at + step))]!;
}

export interface RowKeysOptions {
  /** The rows shown, in order. */
  ids: readonly string[];
  /** The row the keyboard cursor is on. */
  cursor: string | null;
  setCursor: (id: string) => void;
  /** Toggles the row's selection (X). */
  toggle: (id: string) => void;
  /** Opens the row's details (Space or Enter). */
  open: (id: string) => void;
  /** Rows carry data-job="<id>" so the cursor can be scrolled into view. */
  rowAttr?: string;
}

/**
 * The row shortcuts of the history list (GONZBD-158): J and K move the
 * cursor, X selects the row under it, Space (or Enter) opens its details.
 * Nothing fires while the user types in a field, inside a dialog or menu, or
 * on a button that Space would activate by itself. The queue has its own
 * handler with the same J, K and X (it also pauses and removes); the keys
 * mean the same on both screens.
 */
export function useRowKeys(o: RowKeysOptions) {
  const ref = useRef(o);
  useEffect(() => {
    ref.current = o;
  });
  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || e.defaultPrevented) return;
      if (isTextField(e.target)) return;
      const t = e.target as HTMLElement | null;
      if (t?.closest?.('[role="dialog"], [role="menu"]')) return;
      const cur = ref.current;
      const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;
      switch (key) {
        case "j":
        case "k": {
          const next = stepCursor(cur.ids, cur.cursor, key === "j" ? 1 : -1);
          if (next === null) return;
          e.preventDefault();
          cur.setCursor(next);
          const attr = cur.rowAttr ?? "data-job";
          document
            .querySelector(`tr[${attr}="${CSS.escape(next)}"]`)
            ?.scrollIntoView?.({ block: "nearest" });
          break;
        }
        case "x":
          if (cur.cursor !== null && cur.ids.includes(cur.cursor)) {
            e.preventDefault();
            cur.toggle(cur.cursor);
          }
          break;
        case " ":
        case "Enter":
          if (isActivatable(e.target)) return;
          if (cur.cursor !== null && cur.ids.includes(cur.cursor)) {
            e.preventDefault();
            cur.open(cur.cursor);
          }
          break;
      }
    };
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, []);
}
