import {
  closestCenter,
  DndContext,
  DragOverlay,
  MeasuringStrategy,
  PointerSensor,
  pointerWithin,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
  type Announcements,
  type CollisionDetection,
  type DragEndEvent,
  type DragOverEvent,
  type DragStartEvent,
} from "@dnd-kit/core";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import {
  Alert,
  Button,
  Icon,
  IconButton,
  SegmentedControl,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { cardDef, knownCards } from "../prefs/cards.ts";
import {
  DEFAULT_CARDS,
  layoutOf,
  usePrefs,
  type CardPlacement,
  type CardWidth,
  type SizeClass,
} from "../prefs/prefs.tsx";
import { useSizeClass } from "../prefs/sizeClass.ts";
import { navigate, useRoute } from "../router.ts";
import {
  groupOf,
  hiddenCards,
  hideCard,
  reorderWithin,
  setWidth,
  showCard,
  step,
  visibleIds,
} from "./editLayout.ts";

/** The height of a grid row of the dashboard (cards.css: grid-auto-rows). */
const ROW = 2;

const SIZES = [
  { value: "s", label: "S" },
  { value: "m", label: "M" },
  { value: "l", label: "L" },
];

interface EditApi {
  editing: boolean;
  move: (id: string, delta: -1 | 1) => void;
  hide: (id: string) => void;
  size: (id: string, width: CardWidth) => void;
  /** Registers the drag handle of a card, so focus can return to it after a move. */
  handle: (id: string, el: HTMLButtonElement | null) => void;
}

const EditContext = createContext<EditApi>({
  editing: false,
  move: () => undefined,
  hide: () => undefined,
  size: () => undefined,
  handle: () => undefined,
});

const label = (id: string) => cardDef(id)?.label ?? id;

/** Pointer first, so the card under the pointer is the one a drag is over; the nearest card otherwise. */
const detect: CollisionDetection = (args) => {
  const hit = pointerWithin(args);
  return hit.length > 0 ? hit : closestCenter(args);
};

/**
 * One card of the dashboard grid. In edit mode it is the same card with its live data, plus a bar
 * over its top edge with the drag handle, the width and Hide; the card itself is inert, so a click
 * does not follow a link of the card.
 */
export function PlacedCard({
  id,
  width,
  stat,
  children,
}: {
  id: string;
  width: CardWidth;
  stat: boolean;
  children: ReactNode;
}) {
  const ed = useContext(EditContext);
  const drag = useDraggable({ id, disabled: !ed.editing });
  const drop = useDroppable({ id, disabled: !ed.editing });
  const name = label(id);
  // The grid packs cards like masonry: rows are 2px high and a card spans as many as its content
  // needs, so a tall card does not stretch its neighbours and the dense flow fills the gaps.
  const [rows, setRows] = useState(0);
  const box = useRef<HTMLDivElement | null>(null);
  useLayoutEffect(() => {
    const el = box.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const measure = () =>
      setRows(Math.max(1, Math.ceil(el.getBoundingClientRect().height / ROW)));
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  const setRef = useCallback(
    (el: HTMLDivElement | null) => {
      box.current = el;
      drag.setNodeRef(el);
      drop.setNodeRef(el);
    },
    // The dnd-kit setters are stable.
    [],
  );
  const key = (e: KeyboardEvent) => {
    const delta =
      e.key === "ArrowLeft" || e.key === "ArrowUp"
        ? -1
        : e.key === "ArrowRight" || e.key === "ArrowDown"
          ? 1
          : 0;
    if (delta === 0) return;
    e.preventDefault();
    ed.move(id, delta);
  };
  return (
    <div
      ref={setRef}
      className={
        `gz-card gz-card--${width}${stat ? " gz-card--stat" : ""}` +
        (ed.editing ? " gz-card--editing" : "") +
        (drag.isDragging ? " gz-card--dragging" : "")
      }
      data-card={id}
      style={rows ? { gridRowEnd: `span ${rows}` } : undefined}
    >
      {ed.editing && (
        <div
          className="gz-cardedit"
          role="toolbar"
          aria-label={t("dashboard.edit.toolbar", { name })}
        >
          <button
            type="button"
            className="gz-cardedit__grip"
            ref={(el) => {
              drag.setActivatorNodeRef(el);
              ed.handle(id, el);
            }}
            {...drag.attributes}
            aria-roledescription={t("dashboard.edit.handle")}
            aria-label={t("customize.customize.move", { name })}
            onKeyDown={key}
            {...drag.listeners}
          >
            <Icon name="grip-vertical" size={16} />
          </button>
          <span className="gz-cardedit__name">{name}</span>
          <span className="gz-cardedit__step">
            <IconButton
              icon="chevron-left"
              size={15}
              label={t("dashboard.edit.earlier", { name })}
              onClick={() => ed.move(id, -1)}
            />
            <IconButton
              icon="chevron-right"
              size={15}
              label={t("dashboard.edit.later", { name })}
              onClick={() => ed.move(id, 1)}
            />
          </span>
          <SegmentedControl
            options={SIZES}
            value={width}
            mono
            aria-label={t("customize.customize.width", { name })}
            onChange={(w) => ed.size(id, w as CardWidth)}
          />
          <IconButton
            icon="eye-off"
            size={15}
            label={t("customize.customize.hide", { name })}
            onClick={() => ed.hide(id)}
          />
        </div>
      )}
      <div className="gz-card__body" inert={ed.editing}>
        {children}
      </div>
    </div>
  );
}

/**
 * Edit mode of the dashboard (the #/customize address): the live dashboard stays on screen and its
 * cards become movable. The layout being edited is a draft; Done saves it to the preferences and
 * Cancel drops it. children draws the grids from the cards it is given.
 */
export function LayoutEditor({
  inUse,
  children,
}: {
  /** Whether the protocol section of a group is in use, so its cards show on the dashboard. */
  inUse: (group: string) => boolean;
  children: (v: { cards: CardPlacement[]; editing: boolean }) => ReactNode;
}) {
  const { prefs, loaded, save } = usePrefs();
  const editing = useRoute() === "customize" && loaded;
  // The layout is the one of the size of the window; the draft belongs to the size it was started in,
  // so a resize shows the saved layout of the new size and Done saves only the size being shown.
  const size = useSizeClass();
  const [draftOf, setDraftOf] = useState<{
    size: SizeClass;
    cards: CardPlacement[];
  } | null>(null);
  const draft = draftOf?.size === size ? draftOf.cards : null;
  const setDraft = (cards: CardPlacement[] | null) =>
    setDraftOf(cards ? { size, cards } : null);
  const saved = knownCards(layoutOf(prefs.dashboard, size));
  const cards = editing ? (draft ?? saved) : saved;
  // Leaving edit mode, by Done, Cancel or the back button, drops what was not saved.
  useEffect(() => {
    if (!editing) setDraft(null);
  }, [editing]);

  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [adding, setAdding] = useState(false);
  const [active, setActive] = useState<string | null>(null);
  const handles = useRef<Record<string, HTMLButtonElement | null>>({});
  const focusId = useRef<string | null>(null);
  const addList = useRef<HTMLDivElement | null>(null);
  const toggle = () => document.getElementById("gz-editbar-toggle");
  const before = useRef<CardPlacement[] | null>(null);

  const edit = (fn: (c: CardPlacement[]) => CardPlacement[]) =>
    setDraftOf((d) => ({
      size,
      cards: fn(d?.size === size ? d.cards : saved),
    }));

  // After a change the card is drawn at its new place; give its handle focus again.
  useEffect(() => {
    const id = focusId.current;
    focusId.current = null;
    if (id) handles.current[id]?.focus();
  });

  const api: EditApi = {
    editing,
    handle: (id, el) => {
      handles.current[id] = el;
    },
    move: (id, delta) => {
      const r = step(cards, id, delta);
      if (!r) return;
      setDraft(r.cards);
      focusId.current = id;
      setStatus(
        t("customize.customize.moved", {
          name: label(id),
          position: r.position,
          total: r.total,
        }),
      );
    },
    size: (id, w) => edit((c) => setWidth(c, id, w)),
    hide: (id) => {
      const ids = visibleIds(cards, groupOf(id));
      const at = ids.indexOf(id);
      focusId.current = ids[at + 1] ?? ids[at - 1] ?? null;
      edit((c) => hideCard(c, id));
      setStatus(t("dashboard.edit.hidden", { name: label(id) }));
      if (!focusId.current) toggle()?.focus();
    },
  };

  const available = hiddenCards(cards);
  function add(id: string, index: number) {
    edit((c) => showCard(c, id));
    setStatus(t("customize.customize.added", { name: label(id) }));
    // The item leaves the list: focus the next one, or the button that opened the list.
    requestAnimationFrame(() => {
      const items = addList.current?.querySelectorAll("button") ?? [];
      (items[Math.min(index, items.length - 1)] ?? toggle())?.focus();
      document
        .querySelector(`[data-card="${id}"]`)
        ?.scrollIntoView?.({ block: "nearest" });
    });
  }

  async function done() {
    setBusy(true);
    setError("");
    try {
      await save({ dashboard: { layouts: { [size]: cards } } });
      navigate("dashboard");
    } catch (e) {
      setError(
        e instanceof Error ? e.message : t("customize.customize.saveError"),
      );
    }
    setBusy(false);
  }

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
  );
  const place = (id: string | number) => {
    const g = groupOf(String(id));
    const ids = visibleIds(cards, g);
    return {
      name: label(String(id)),
      position: ids.indexOf(String(id)) + 1,
      total: ids.length,
    };
  };
  const announcements: Announcements = {
    onDragStart: ({ active: a }) =>
      t("dashboard.edit.pickedUp", { name: label(String(a.id)) }),
    onDragOver: () => undefined,
    onDragEnd: ({ active: a }) => t("customize.customize.moved", place(a.id)),
    onDragCancel: ({ active: a }) =>
      t("dashboard.edit.cancelled", { name: label(String(a.id)) }),
  };
  const onStart = (e: DragStartEvent) => {
    before.current = cards;
    setActive(String(e.active.id));
  };
  // The cards reflow while the drag goes on: the grid is the real one, so it places them itself.
  const onOver = (e: DragOverEvent) => {
    if (!e.over) return;
    edit((c) => reorderWithin(c, String(e.active.id), String(e.over!.id)));
  };
  const onEnd = (e: DragEndEvent) => {
    setActive(null);
    focusId.current = String(e.active.id);
  };
  const onCancel = () => {
    setActive(null);
    if (before.current) setDraft(before.current);
  };

  return (
    <EditContext.Provider value={api}>
      <DndContext
        sensors={sensors}
        collisionDetection={detect}
        measuring={{ droppable: { strategy: MeasuringStrategy.Always } }}
        accessibility={{
          announcements,
          screenReaderInstructions: {
            draggable: t("dashboard.edit.instructions"),
          },
          restoreFocus: false,
        }}
        onDragStart={onStart}
        onDragOver={onOver}
        onDragEnd={onEnd}
        onDragCancel={onCancel}
      >
        {editing && (
          <section
            className="az-card gz-editbar"
            aria-label={t("dashboard.edit.bar")}
          >
            <div className="gz-editbar__row">
              <span className="gz-editbar__text">
                <Icon name="layers" size={16} />
                {t("dashboard.edit.banner")}
              </span>
              <span className="gz-editbar__btns">
                <Button
                  variant="secondary"
                  size="sm"
                  icon="plus"
                  id="gz-editbar-toggle"
                  aria-expanded={adding}
                  aria-controls="gz-editbar-add"
                  onClick={() => setAdding((a) => !a)}
                >
                  {t("dashboard.edit.addCard", { count: available.length })}
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  icon="rotate-ccw"
                  onClick={() => {
                    setDraft(DEFAULT_CARDS);
                    setStatus(t("dashboard.edit.reset"));
                  }}
                >
                  {t("customize.customize.reset")}
                </Button>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => navigate("dashboard")}
                >
                  {t("common.cancel")}
                </Button>
                <Button
                  size="sm"
                  icon="check"
                  disabled={busy}
                  onClick={() => void done()}
                >
                  {t("common.done")}
                </Button>
              </span>
            </div>
            {adding && (
              <div
                id="gz-editbar-add"
                className="gz-editbar__add"
                ref={addList}
              >
                {available.length === 0 && (
                  <p className="gz-editbar__none">
                    {t("customize.customize.allAdded")}
                  </p>
                )}
                {available.map((d, i) => (
                  <div key={d.id} className="gz-editbar__item">
                    <Icon name={d.icon} size={16} />
                    <span className="gz-editbar__itemtext">
                      <b>{d.label}</b>
                      <span>{d.sub}</span>
                      {!inUse(groupOf(d.id)) && (
                        <span>{t("dashboard.edit.unused")}</span>
                      )}
                    </span>
                    <IconButton
                      icon="plus"
                      label={t("customize.customize.addCard", {
                        name: d.label,
                      })}
                      onClick={() => add(d.id, i)}
                    />
                  </div>
                ))}
              </div>
            )}
          </section>
        )}
        {editing && error && (
          <Alert tone="bad" title={t("customize.customize.saveError")}>
            {error}
          </Alert>
        )}
        <p className="sr-only gz-editlive" role="status" aria-live="polite">
          {status}
        </p>
        {children({ cards, editing })}
        <DragOverlay dropAnimation={null}>
          {active && (
            <div className="gz-dragchip">
              <Icon name={cardDef(active)?.icon ?? "layers"} size={16} />
              {label(active)}
            </div>
          )}
        </DragOverlay>
      </DndContext>
    </EditContext.Provider>
  );
}
