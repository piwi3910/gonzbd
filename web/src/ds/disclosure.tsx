import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
  type RefObject,
} from "react";
import { createPortal } from "react-dom";
import { Icon } from "./Icon.tsx";
import type { Styled } from "./util.ts";

export interface AccordionItem {
  id: string;
  title: ReactNode;
  icon?: string;
  meta?: ReactNode;
  content?: ReactNode;
}

export interface AccordionProps extends Styled {
  items?: AccordionItem[];
  multiple?: boolean;
  defaultOpen?: string[];
}

export function Accordion({
  items = [],
  multiple,
  defaultOpen = [],
  className = "",
  style,
}: AccordionProps) {
  const [open, setOpen] = useState<string[]>(defaultOpen);
  const toggle = (id: string) =>
    setOpen((o) =>
      o.includes(id) ? o.filter((x) => x !== id) : multiple ? [...o, id] : [id],
    );
  return (
    <div className={`az-accordion ${className}`.trim()} style={style}>
      {items.map((it) => {
        const isOpen = open.includes(it.id);
        return (
          <div
            key={it.id}
            className={"az-acc__item" + (isOpen ? " az-acc__item--open" : "")}
          >
            <button
              type="button"
              className="az-acc__trigger"
              aria-expanded={isOpen}
              onClick={() => toggle(it.id)}
            >
              {it.icon && (
                <Icon
                  name={it.icon}
                  size={15}
                  style={{ color: "var(--az-muted)" }}
                />
              )}
              <span>{it.title}</span>
              {it.meta && <span className="az-acc__meta">{it.meta}</span>}
              <Icon
                name="chevron-down"
                size={15}
                className="az-acc__chev"
                style={it.meta ? { marginLeft: 12 } : { marginLeft: "auto" }}
              />
            </button>
            <div className="az-acc__panel">
              <div className="az-acc__inner">
                <div className="az-acc__content">{it.content}</div>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

export interface MenuItem {
  label?: ReactNode;
  icon?: string;
  kbd?: ReactNode;
  danger?: boolean;
  disabled?: boolean;
  divider?: boolean;
  heading?: ReactNode;
  onSelect?: () => void;
}

export interface DropdownMenuProps extends Styled {
  trigger: ReactNode;
  items?: MenuItem[];
  align?: "start" | "end";
  /** Forces the menu open (used for static renderings). */
  open?: boolean;
}

/** Gap between a trigger and its floating panel, and the margin kept to the viewport edge. */
const MENU_GAP = 6;
const MENU_EDGE = 8;

export interface MenuPlacement {
  top: number;
  left: number;
  /** True when the panel opens above the trigger. */
  above: boolean;
  /** The tallest the panel may be on its side of the trigger; it scrolls beyond that. */
  maxHeight: number;
}

/**
 * Where a fixed-position panel of `size` goes for a trigger at `trigger`: below it,
 * flipped above when it does not fit below and there is more room above, aligned
 * to the trigger's start or end edge and kept inside the viewport. A panel taller
 * than the room on its side is capped with maxHeight.
 */
export function placeMenu(
  trigger: { top: number; bottom: number; left: number; right: number },
  size: { width: number; height: number },
  viewport: { width: number; height: number },
  align: "start" | "end",
): MenuPlacement {
  const below = trigger.bottom + MENU_GAP;
  const roomBelow = viewport.height - MENU_EDGE - below;
  const roomAbove = trigger.top - MENU_GAP - MENU_EDGE;
  const above = size.height > roomBelow && roomAbove > roomBelow;
  const maxHeight = Math.max(0, above ? roomAbove : roomBelow);
  const height = Math.min(size.height, maxHeight);
  const wanted = align === "end" ? trigger.right - size.width : trigger.left;
  const left = Math.max(
    MENU_EDGE,
    Math.min(wanted, viewport.width - size.width - MENU_EDGE),
  );
  return {
    top: above ? trigger.top - MENU_GAP - height : below,
    left,
    above,
    maxHeight,
  };
}

/**
 * The menu panel rendered in document.body with fixed positioning computed from
 * the trigger, so no ancestor's overflow or stacking context can clip or cover it.
 */
function FloatingMenu({
  anchorRef,
  align,
  panelRef,
  children,
}: {
  anchorRef: RefObject<HTMLElement | null>;
  align: "start" | "end";
  panelRef: RefObject<HTMLDivElement | null>;
  children: ReactNode;
}) {
  const [pos, setPos] = useState<MenuPlacement | null>(null);
  const update = useCallback(() => {
    const panel = panelRef.current;
    const anchor = anchorRef.current;
    if (!anchor || !panel) return;
    const next = placeMenu(
      anchor.getBoundingClientRect(),
      {
        width: panel.offsetWidth,
        // scrollHeight is the natural height even while maxHeight caps the panel.
        height: panel.scrollHeight + panel.offsetHeight - panel.clientHeight,
      },
      { width: window.innerWidth, height: window.innerHeight },
      align,
    );
    setPos((p) =>
      p &&
      p.top === next.top &&
      p.left === next.left &&
      p.above === next.above &&
      p.maxHeight === next.maxHeight
        ? p
        : next,
    );
  }, [anchorRef, align, panelRef]);
  useLayoutEffect(update, [update]);
  useEffect(() => {
    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);
    // Layout can move the trigger or grow the panel without a resize or scroll
    // (a list loading above the trigger, more items arriving): follow it once
    // per frame while the menu is open. update() sets no state when nothing moved.
    let frame = requestAnimationFrame(function tick() {
      update();
      frame = requestAnimationFrame(tick);
    });
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
    };
  }, [update]);
  return createPortal(
    <div
      ref={panelRef}
      className="az-menu az-menu--float"
      role="menu"
      data-placement={pos?.above ? "above" : "below"}
      style={{
        top: pos?.top ?? 0,
        left: pos?.left ?? 0,
        maxHeight: pos?.maxHeight,
        visibility: pos ? "visible" : "hidden",
      }}
    >
      {children}
    </div>,
    document.body,
  );
}

export function DropdownMenu({
  trigger,
  items = [],
  align = "start",
  open: forced,
  className = "",
  style,
}: DropdownMenuProps) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const isOpen = forced != null ? forced : open;
  useEffect(() => {
    if (!open) return;
    const off = (e: MouseEvent) => {
      const t = e.target as Node;
      if (ref.current?.contains(t) || panelRef.current?.contains(t)) return;
      setOpen(false);
    };
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", off);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", off);
      document.removeEventListener("keydown", esc);
    };
  }, [open]);
  const menuItems = (
    <>
      {items.map((it, k) =>
        it.divider ? (
          <div key={k} className="az-menu__sep" role="separator" />
        ) : it.heading ? (
          <div key={k} className="az-menu__label">
            {it.heading}
          </div>
        ) : (
          <button
            key={k}
            type="button"
            role="menuitem"
            disabled={it.disabled}
            className={
              "az-menu__item" + (it.danger ? " az-menu__item--danger" : "")
            }
            onClick={() => {
              setOpen(false);
              it.onSelect?.();
            }}
          >
            {it.icon && <Icon name={it.icon} size={15} />}
            {it.label}
            {it.kbd && <span className="az-menu__kbd">{it.kbd}</span>}
          </button>
        ),
      )}
    </>
  );
  return (
    <div ref={ref} className={`az-menu-wrap ${className}`.trim()} style={style}>
      <span
        onClick={() => setOpen((o) => !o)}
        style={{ display: "inline-flex" }}
      >
        {trigger}
      </span>
      {isOpen &&
        (forced != null ? (
          <div
            className={"az-menu" + (align === "end" ? " az-menu--end" : "")}
            role="menu"
          >
            {menuItems}
          </div>
        ) : (
          <FloatingMenu anchorRef={ref} align={align} panelRef={panelRef}>
            {menuItems}
          </FloatingMenu>
        ))}
    </div>
  );
}
