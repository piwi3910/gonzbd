import {
  useEffect,
  useRef,
  useState,
  type DragEvent,
  type KeyboardEvent,
} from "react";
import {
  Alert,
  Button,
  Icon,
  IconButton,
  SegmentedControl,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  availableCards,
  cardDef,
  knownCards,
  move,
  SPAN,
} from "../prefs/cards.ts";
import {
  DEFAULT_CARDS,
  usePrefs,
  type CardPlacement,
  type CardWidth,
} from "../prefs/prefs.tsx";
import { navigate } from "../router.ts";
import "./customize.css";

const SIZES = [
  { value: "s", label: "S" },
  { value: "m", label: "M" },
  { value: "l", label: "L" },
];

/** What a drag carries: a card of the layout by id, or one from the Add cards list. */
const DRAG = "application/x-gonzbd-card";

/**
 * The customize screen of the Customize artboard: drag the cards to reorder
 * them (or move them with the arrow keys on the handle), pick a width, hide
 * what you do not use and add cards from the list at the side. Done saves the
 * layout to the preferences; Cancel leaves it as it was.
 */
export function Customize() {
  const { prefs, loaded, save } = usePrefs();
  const [cards, setCards] = useState<CardPlacement[]>(() =>
    knownCards(prefs.dashboard.cards),
  );
  const seeded = useRef(loaded);
  // The saved layout becomes the draft once the preferences arrive.
  useEffect(() => {
    if (loaded && !seeded.current) {
      seeded.current = true;
      setCards(knownCards(prefs.dashboard.cards));
    }
  }, [loaded, prefs.dashboard.cards]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [over, setOver] = useState<number | null>(null);
  const [status, setStatus] = useState("");
  const handles = useRef<Record<string, HTMLButtonElement | null>>({});

  const update = (id: string, p: Partial<CardPlacement>) =>
    setCards((l) => l.map((c) => (c.id === id ? { ...c, ...p } : c)));

  function moveTo(id: string, to: number) {
    setCards((l) =>
      move(
        l,
        l.findIndex((c) => c.id === id),
        to,
      ),
    );
  }
  /** Inserts a card of the Add list at index (default: the end). */
  function add(id: string, at = cards.length) {
    const def = cardDef(id);
    if (!def || cards.some((c) => c.id === id)) return;
    setCards((l) => {
      const next = [...l];
      next.splice(at, 0, { id, width: def.width, hidden: false });
      return next;
    });
    setStatus(t("customize.customize.added", { name: def.label }));
  }

  function key(e: KeyboardEvent, id: string, i: number) {
    const to =
      e.key === "ArrowUp" || e.key === "ArrowLeft"
        ? i - 1
        : e.key === "ArrowDown" || e.key === "ArrowRight"
          ? i + 1
          : null;
    if (to === null || to < 0 || to >= cards.length) return;
    e.preventDefault();
    moveTo(id, to);
    setStatus(
      t("customize.customize.moved", {
        name: cardDef(id)?.label ?? id,
        position: to + 1,
        total: cards.length,
      }),
    );
    // The handle is re-rendered at its new place; give it focus again.
    requestAnimationFrame(() => handles.current[id]?.focus());
  }

  function drop(e: DragEvent, at: number) {
    e.preventDefault();
    setOver(null);
    const id = e.dataTransfer.getData(DRAG);
    if (!id) return;
    if (cards.some((c) => c.id === id))
      moveTo(id, Math.min(at, cards.length - 1));
    else add(id, at);
  }

  async function done() {
    setBusy(true);
    setError("");
    try {
      await save({ dashboard: { cards } });
      navigate("dashboard");
    } catch (e) {
      setError(
        e instanceof Error ? e.message : t("customize.customize.saveError"),
      );
      setBusy(false);
    }
  }

  const available = availableCards(cards);
  return (
    <>
      <h1 className="sr-only">{t("customize.customize.title")}</h1>
      <div className="az-card gz-cust__banner">
        <span className="gz-cust__bannertext">
          <Icon name="layers" size={16} />
          {t("customize.customize.banner")}
        </span>
        <span className="gz-cust__btns">
          <Button
            variant="ghost"
            size="sm"
            icon="rotate-ccw"
            onClick={() => setCards(DEFAULT_CARDS)}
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
      {error && (
        <Alert tone="bad" title={t("customize.customize.saveError")}>
          {error}
        </Alert>
      )}
      <p className="gz-cust__live" role="status" aria-live="polite">
        {status}
      </p>
      <div className="gz-cust">
        <div
          className="gz-cust__grid"
          aria-label={t("customize.customize.cardsAria")}
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => drop(e, cards.length)}
        >
          {cards.map((c, i) => {
            const def = cardDef(c.id)!;
            return (
              <div
                key={c.id}
                className={
                  "az-card gz-cust__card" +
                  (c.hidden ? " gz-cust__card--hidden" : "") +
                  (over === i ? " gz-cust__card--over" : "")
                }
                style={{ gridColumn: `span ${SPAN[c.width]}` }}
                data-card={c.id}
                draggable
                onDragStart={(e) => e.dataTransfer.setData(DRAG, c.id)}
                onDragOver={(e) => {
                  e.preventDefault();
                  setOver(i);
                }}
                onDragLeave={() => setOver((o) => (o === i ? null : o))}
                onDrop={(e) => {
                  e.stopPropagation();
                  drop(e, i);
                }}
              >
                <div className="gz-cust__head">
                  <span className="gz-cust__name">
                    <button
                      type="button"
                      className="gz-cust__grip"
                      aria-label={t("customize.customize.move", {
                        name: def.label,
                      })}
                      ref={(el) => {
                        handles.current[c.id] = el;
                      }}
                      onKeyDown={(e) => key(e, c.id, i)}
                    >
                      <Icon name="grip-vertical" size={16} />
                    </button>
                    <Icon name={def.icon} size={15} />
                    <b>{def.label}</b>
                  </span>
                  <span className="gz-cust__ctl">
                    <SegmentedControl
                      options={SIZES}
                      value={c.width}
                      mono
                      aria-label={t("customize.customize.width", {
                        name: def.label,
                      })}
                      onChange={(w) => update(c.id, { width: w as CardWidth })}
                    />
                    <IconButton
                      icon={c.hidden ? "eye-off" : "eye"}
                      label={
                        c.hidden
                          ? t("customize.customize.show", { name: def.label })
                          : t("customize.customize.hide", { name: def.label })
                      }
                      aria-pressed={c.hidden}
                      onClick={() => update(c.id, { hidden: !c.hidden })}
                    />
                  </span>
                </div>
                <div
                  className="gz-cust__preview"
                  style={{ height: c.width === "s" ? 60 : 90 }}
                />
              </div>
            );
          })}
          {cards.length === 0 && (
            <p className="gz-cust__empty">{t("customize.customize.noCards")}</p>
          )}
        </div>
        <section className="az-card gz-cust__add" aria-labelledby="cust-add">
          <div>
            <h2 id="cust-add" className="gz-cust__addtitle">
              {t("customize.customize.addCards")}
            </h2>
            <p className="gz-cust__addsub">
              {t("customize.customize.dragOnto")}
            </p>
          </div>
          {available.length === 0 && (
            <p className="gz-cust__addsub">
              {t("customize.customize.allAdded")}
            </p>
          )}
          {available.map((d) => (
            <div
              key={d.id}
              className="gz-cust__item"
              draggable
              onDragStart={(e) => e.dataTransfer.setData(DRAG, d.id)}
            >
              <span className="gz-cust__name">
                <Icon name={d.icon} size={16} />
                <span>
                  <b>{d.label}</b>
                  <br />
                  <span className="gz-cust__addsub">{d.sub}</span>
                </span>
              </span>
              <IconButton
                icon="plus"
                label={t("customize.customize.addCard", { name: d.label })}
                onClick={() => add(d.id)}
              />
            </div>
          ))}
        </section>
      </div>
    </>
  );
}
