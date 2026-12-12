import { useEffect, useRef, useState, type ReactNode } from "react";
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
  const isOpen = forced != null ? forced : open;
  useEffect(() => {
    if (!open) return;
    const off = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node))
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
  return (
    <div ref={ref} className={`az-menu-wrap ${className}`.trim()} style={style}>
      <span
        onClick={() => setOpen((o) => !o)}
        style={{ display: "inline-flex" }}
      >
        {trigger}
      </span>
      {isOpen && (
        <div
          className={"az-menu" + (align === "end" ? " az-menu--end" : "")}
          role="menu"
        >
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
        </div>
      )}
    </div>
  );
}
