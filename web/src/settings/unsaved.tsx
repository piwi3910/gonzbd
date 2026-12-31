import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Button, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

/** The cards of a pane: a section of the old panes, a ds section, a v2 panel. */
const CARD = "section.az-set-section, section.gz-set-box, section.gz2-panel";
/** The buttons that save a card: the footer of a section, the head actions of a box or a panel. */
const SAVE =
  ".az-set-section__foot button, .gz-set-box__head button, .gz2-panel__head button, .gz2-panel__foot button";
/** A control that is not a setting: a search box, a file picker, anything marked. */
const IGNORED =
  "[data-unsaved-ignore], input[type=search], input[type=file], [role=searchbox], [role=combobox]";
/** A toast of success this long after a click on a save button counts as that save. */
const SAVE_WINDOW_MS = 20_000;

interface Entry {
  /** The card's controls when the user first touched it, or null before. */
  baseline: string | null;
  touched: boolean;
  saveAt: number;
}

export interface Unsaved {
  el: HTMLElement;
  /** The card's heading. */
  title: string;
}

const controls = (card: HTMLElement) =>
  Array.from(
    card.querySelectorAll<HTMLInputElement>("input, select, textarea"),
  ).filter((c) => !c.matches(IGNORED) && !c.closest("[data-unsaved-ignore]"));

/** What the user could have changed in a card, as one string. */
function snapshot(card: HTMLElement): string {
  return controls(card)
    .map((c) =>
      c.type === "checkbox" || c.type === "radio"
        ? c.checked
          ? "1"
          : "0"
        : c.value,
    )
    .join("\u0001");
}

const titleOf = (card: HTMLElement) =>
  card.querySelector("h2, h3")?.textContent?.trim() ||
  card.getAttribute("aria-label") ||
  t("settings.v2.unsaved.section");

/**
 * Finds the cards of a pane whose controls the user changed and has not saved.
 *
 * A card is the unit (one section, one panel): it keeps its own Save, because the cards save separate
 * resources. The guard takes the card's controls as they were when the user first reached them, watches
 * input and change events and compares; a success toast right after a click on a save button of the card
 * makes it clean. A failed save stays unsaved. Controls of a dialog are not part of a card.
 */
export function useUnsavedGuard() {
  const root = useRef<HTMLDivElement | null>(null);
  const entries = useRef(new Map<HTMLElement, Entry>());
  const [list, setList] = useState<Unsaved[]>([]);
  // The children of a card that reacts to this key start over (Discard).
  const [epoch, setEpoch] = useState(0);

  const refresh = useCallback(() => {
    const next: Unsaved[] = [];
    for (const [el, e] of entries.current) {
      if (!el.isConnected) {
        entries.current.delete(el);
        continue;
      }
      if (!e.touched) continue;
      if (e.baseline === null || snapshot(el) !== e.baseline)
        next.push({ el, title: titleOf(el) });
    }
    setList((prev) =>
      prev.length === next.length && prev.every((p, i) => p.el === next[i]?.el)
        ? prev
        : next,
    );
  }, []);

  const cardOf = (target: EventTarget | null): HTMLElement | null =>
    target instanceof Element ? target.closest<HTMLElement>(CARD) : null;

  const entry = (card: HTMLElement): Entry => {
    let e = entries.current.get(card);
    if (!e) {
      e = { baseline: null, touched: false, saveAt: 0 };
      entries.current.set(card, e);
    }
    return e;
  };

  /** The element that holds the cards; set as the ref of the pane body. */
  const attach = useCallback((node: HTMLDivElement | null) => {
    root.current?.removeEventListener("pointerdown", onReach, true);
    root.current?.removeEventListener("focusin", onReach, true);
    root.current?.removeEventListener("keydown", onReach, true);
    root.current?.removeEventListener("input", onEdit, true);
    root.current?.removeEventListener("change", onEdit, true);
    root.current?.removeEventListener("click", onClick, true);
    root.current = node;
    node?.addEventListener("pointerdown", onReach, true);
    node?.addEventListener("focusin", onReach, true);
    node?.addEventListener("keydown", onReach, true);
    node?.addEventListener("input", onEdit, true);
    node?.addEventListener("change", onEdit, true);
    node?.addEventListener("click", onClick, true);
    // The handlers only touch refs, so one set serves every render.
  }, []);

  function onReach(ev: Event) {
    const card = cardOf(ev.target);
    if (!card) return;
    if (ev.target instanceof Element && ev.target.matches(IGNORED)) return;
    const e = entry(card);
    // Before the first change: the values the card was loaded with.
    if (!e.touched && e.baseline === null) e.baseline = snapshot(card);
  }
  function onEdit(ev: Event) {
    const card = cardOf(ev.target);
    if (!card) return;
    if (ev.target instanceof Element && ev.target.matches(IGNORED)) return;
    if (
      ev.target instanceof Element &&
      ev.target.closest("[data-unsaved-ignore]")
    )
      return;
    entry(card).touched = true;
    // Not now: a render between this listener and React's own onChange would put the old value back.
    window.setTimeout(refresh, 0);
  }
  function onClick(ev: Event) {
    if (!(ev.target instanceof Element)) return;
    const btn = ev.target.closest(SAVE);
    const card = btn ? cardOf(btn) : null;
    if (card) entry(card).saveAt = Date.now();
  }

  /** Called with every success toast: the cards whose save button was just pressed are saved. */
  const saved = useCallback(() => {
    const now = Date.now();
    let any = false;
    for (const e of entries.current.values()) {
      if (e.touched && now - e.saveAt < SAVE_WINDOW_MS) {
        e.touched = false;
        e.baseline = null;
        e.saveAt = 0;
        any = true;
      }
    }
    if (any) refresh();
  }, [refresh]);

  /** Presses the save button of every card with changes. Returns how many it pressed. */
  const saveAll = useCallback(() => {
    let n = 0;
    for (const [el, e] of entries.current) {
      if (!e.touched || !el.isConnected) continue;
      const btns = Array.from(
        el.querySelectorAll<HTMLButtonElement>(
          ".az-set-section__foot button.az-btn--primary, .gz2-panel__foot button.az-btn--primary, " +
            ".gz-set-box__head button.az-btn--primary, .gz2-panel__head button.az-btn--primary",
        ),
      ).filter((b) => !b.disabled);
      const save = btns[btns.length - 1];
      if (save) {
        save.click();
        n++;
      }
    }
    return n;
  }, []);

  const discard = useCallback(() => {
    entries.current.clear();
    setList([]);
    setEpoch((n) => n + 1);
  }, []);

  /** Forget everything (the pane changed). */
  const reset = useCallback(() => {
    entries.current.clear();
    setList([]);
  }, []);

  return { attach, list, saved, saveAll, discard, reset, epoch, refresh };
}

/**
 * The bar at the foot of a pane while a card has changes nobody saved: which cards, "Save changes"
 * (presses each card's own Save) and "Discard" (loads the pane again). It is the pane-level Save of the
 * v2 design; the cards keep their own button because they save separate things.
 */
export function SaveBar({
  list,
  onSave,
  onDiscard,
}: {
  list: Unsaved[];
  onSave: () => void;
  onDiscard: () => void;
}) {
  if (list.length === 0) return null;
  const names = list.map((u) => u.title).join(", ");
  return (
    <div
      className="gz-savebar"
      role="region"
      aria-label={t("settings.v2.unsaved.title")}
    >
      <span className="gz-savebar__text">
        <strong>{t("settings.v2.unsaved.title")}</strong>
        <span>{names}</span>
      </span>
      <Button variant="ghost" size="sm" onClick={onDiscard}>
        {t("settings.v2.unsaved.discard")}
      </Button>
      <Button size="sm" icon="check" onClick={onSave}>
        {t("settings.v2.unsaved.save")}
      </Button>
    </div>
  );
}

/**
 * Stops a change of address while `names` is not empty: the address is put back, the user is asked, and
 * "Leave" goes where they meant to go. Also asks the browser before the tab closes or reloads.
 */
export function LeaveGuard({
  names,
  children,
}: {
  names: string[];
  children?: ReactNode;
}) {
  const [target, setTarget] = useState("");
  const dirty = names.length > 0;
  const live = useRef({ dirty, from: window.location.href });
  live.current.dirty = dirty;

  useEffect(() => {
    if (!dirty) {
      live.current.from = window.location.href;
      return;
    }
    const unload = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = "";
    };
    window.addEventListener("beforeunload", unload);
    return () => window.removeEventListener("beforeunload", unload);
  }, [dirty]);

  useEffect(() => {
    const onHash = (e: HashChangeEvent) => {
      if (!live.current.dirty) {
        live.current.from = e.newURL;
        return;
      }
      // Put the old address back before anything else reads the new one.
      e.stopImmediatePropagation();
      window.history.replaceState(null, "", e.oldURL);
      setTarget(e.newURL);
    };
    // Capture: runs before the router's own listener on the same target.
    window.addEventListener("hashchange", onHash, true);
    return () => window.removeEventListener("hashchange", onHash, true);
  }, []);

  function leave() {
    const to = target;
    setTarget("");
    live.current.dirty = false;
    window.location.href = to;
  }

  return (
    <>
      {children}
      {target && (
        <Modal
          title={t("settings.v2.leave.title")}
          description={t("settings.v2.leave.body", { names: names.join(", ") })}
          onClose={() => setTarget("")}
          actions={
            <>
              <Button variant="ghost" onClick={() => setTarget("")}>
                {t("settings.v2.leave.stay")}
              </Button>
              <Button variant="danger" onClick={leave}>
                {t("settings.v2.leave.leave")}
              </Button>
            </>
          }
        />
      )}
    </>
  );
}
