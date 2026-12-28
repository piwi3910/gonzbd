import {
  Fragment,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import { t } from "../i18n/index.ts";
import { IconButton } from "./actions.tsx";
import { Icon } from "./Icon.tsx";
import { Kbd } from "./docs.tsx";
import { cx, type Styled } from "./util.ts";

function useEscape(active: boolean, onClose?: () => void) {
  useEffect(() => {
    if (!active || !onClose) return;
    const k = (e: globalThis.KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [active, onClose]);
}

/** Moves focus into a dialog when it opens and back to the opener on close. */
function useFocusReturn(active: boolean) {
  const box = useRef<HTMLDivElement | HTMLElement | null>(null);
  useEffect(() => {
    if (!active) return;
    const opener = document.activeElement as HTMLElement | null;
    const root = box.current;
    if (root && !root.contains(document.activeElement)) {
      const first = root.querySelector<HTMLElement>(
        "input, button, select, textarea, [href], [tabindex]:not([tabindex='-1'])",
      );
      (first ?? root).focus();
    }
    return () => opener?.focus?.();
  }, [active]);
  return box;
}

export interface ModalProps extends Styled {
  open?: boolean;
  title: string;
  description?: ReactNode;
  onClose?: () => void;
  children?: ReactNode;
  actions?: ReactNode;
  inline?: boolean;
  width?: number | string;
}

export function Modal({
  open = true,
  title,
  description,
  onClose,
  children,
  actions,
  inline,
  width,
  className = "",
}: ModalProps) {
  useEscape(open && !inline, onClose);
  const ref = useFocusReturn(open && !inline);
  if (!open) return null;
  const box = (
    <div
      ref={ref as React.RefObject<HTMLDivElement>}
      className={(
        `az-modal${inline ? " az-modal--inline " : " "}` + className
      ).trim()}
      role="dialog"
      aria-modal={inline ? undefined : "true"}
      aria-label={title}
      tabIndex={-1}
      style={{ width }}
      onClick={(e) => e.stopPropagation()}
    >
      <div className="az-modal__head">
        <div>
          <h2 className="az-modal__title">{title}</h2>
          {description && <p className="az-modal__desc">{description}</p>}
        </div>
        {onClose && (
          <IconButton icon="x" label={t("common.close")} onClick={onClose} />
        )}
      </div>
      <div className="az-modal__body">{children}</div>
      {actions && <div className="az-modal__actions">{actions}</div>}
    </div>
  );
  if (inline) return box;
  return (
    <div className="az-backdrop" onClick={onClose}>
      {box}
    </div>
  );
}

export interface DrawerProps extends Styled {
  open?: boolean;
  title: string;
  description?: ReactNode;
  onClose?: () => void;
  children?: ReactNode;
  footer?: ReactNode;
  width?: number | string;
  inline?: boolean;
}

export function Drawer({
  open = true,
  title,
  description,
  onClose,
  children,
  footer,
  width,
  inline,
  className = "",
  style,
}: DrawerProps) {
  useEscape(open && !inline, onClose);
  const ref = useFocusReturn(open && !inline);
  if (!open) return null;
  const panel = (
    <aside
      ref={ref as React.RefObject<HTMLElement>}
      className={cx("az-drawer", inline && "az-drawer--inline", className)}
      role="dialog"
      aria-modal={inline ? undefined : "true"}
      aria-label={title}
      tabIndex={-1}
      style={{ width, ...style }}
      onClick={(e) => e.stopPropagation()}
    >
      <div className="az-drawer__head">
        <div>
          <h2 className="az-drawer__title">{title}</h2>
          {description && <p className="az-drawer__desc">{description}</p>}
        </div>
        {onClose && (
          <IconButton icon="x" label={t("common.close")} onClick={onClose} />
        )}
      </div>
      <div className="az-drawer__body">{children}</div>
      {footer && <div className="az-drawer__foot">{footer}</div>}
    </aside>
  );
  if (inline) return panel;
  return (
    <div className="az-drawer-backdrop" onClick={onClose}>
      {panel}
    </div>
  );
}

export function PropertyList({
  items = [],
  className = "",
  style,
}: {
  items?: { label: ReactNode; value: ReactNode; mono?: boolean }[];
} & Styled) {
  return (
    <dl className={`az-props ${className}`.trim()} style={style}>
      {items.map((it, i) => (
        <Fragment key={i}>
          <dt>{it.label}</dt>
          <dd className={it.mono ? "az-props__mono" : undefined}>{it.value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}

export interface CommandItem {
  id?: string;
  label: string;
  hint?: string;
  keywords?: string;
  group?: string;
  icon?: string;
  /** Shown between the label and the hint, e.g. a protocol badge. */
  badge?: ReactNode;
}

export interface CommandPaletteProps<
  T extends CommandItem = CommandItem,
> extends Styled {
  open?: boolean;
  items?: T[];
  onSelect?: (item: T) => void;
  onClose?: () => void;
  placeholder?: string;
  inline?: boolean;
  defaultQuery?: string;
  /** Replaces the default substring match, e.g. with a ranked search. */
  filter?: (items: T[], query: string) => T[];
  /** Called when the text typed in the search field changes, e.g. to ask the server for more results. */
  onQueryChange?: (query: string) => void;
}

const substring = <T extends CommandItem>(items: T[], q: string) =>
  items.filter((it) =>
    (it.label + " " + (it.hint || "") + " " + (it.keywords || ""))
      .toLowerCase()
      .includes(q.toLowerCase()),
  );

export function CommandPalette<T extends CommandItem = CommandItem>({
  open = true,
  items = [],
  onSelect,
  onClose,
  placeholder = t("ds.overlay.placeholder"),
  inline,
  defaultQuery = "",
  filter = substring,
  onQueryChange,
  className = "",
}: CommandPaletteProps<T>) {
  const [q, setQ] = useState(defaultQuery);
  const [idx, setIdx] = useState(0);
  const list = filter(items, q);
  useEffect(() => {
    setIdx(0);
  }, [q]);
  const ref = useFocusReturn(open && !inline);
  if (!open) return null;
  const choose = (it: T) => {
    onSelect?.(it);
    onClose?.();
  };
  const onKey = (e: KeyboardEvent) => {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setIdx((i) => Math.min(list.length - 1, i + 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setIdx((i) => Math.max(0, i - 1));
    } else if (e.key === "Enter" && list[idx]) choose(list[idx]);
    else if (e.key === "Escape" && onClose) onClose();
  };
  let last: string | undefined;
  const box = (
    <div
      ref={ref as React.RefObject<HTMLDivElement>}
      className={cx("az-cmdk", inline && "az-cmdk--inline", className)}
      role="dialog"
      aria-label={t("ds.overlay.palette")}
      onClick={(e) => e.stopPropagation()}
    >
      <div className="az-cmdk__search">
        <Icon name="search" size={17} />
        <input
          className="az-cmdk__input"
          aria-label={t("ds.overlay.searchCommands")}
          autoFocus={!inline}
          value={q}
          placeholder={placeholder}
          onChange={(e) => {
            setQ(e.target.value);
            onQueryChange?.(e.target.value);
          }}
          onKeyDown={onKey}
        />
        <Kbd>esc</Kbd>
      </div>
      <div
        className="az-cmdk__list"
        role="listbox"
        aria-label={t("ds.overlay.results")}
      >
        {list.length === 0 && (
          <div className="az-cmdk__empty">
            {t("ds.overlay.noResults", { query: q })}
          </div>
        )}
        {list.map((it, i) => {
          const head =
            it.group && it.group !== last ? (
              <div className="az-cmdk__group">{it.group}</div>
            ) : null;
          last = it.group;
          return (
            <Fragment key={it.id || it.label}>
              {head}
              <button
                type="button"
                role="option"
                aria-selected={i === idx}
                className={
                  "az-cmdk__item" + (i === idx ? " az-cmdk__item--active" : "")
                }
                onMouseEnter={() => setIdx(i)}
                onClick={() => choose(it)}
              >
                {it.icon && <Icon name={it.icon} size={16} />}
                <span>{it.label}</span>
                {it.badge}
                {it.hint && <span className="az-cmdk__hint">{it.hint}</span>}
              </button>
            </Fragment>
          );
        })}
      </div>
      <div className="az-cmdk__foot">
        <span>
          <Kbd>{"↑"}</Kbd>
          <Kbd>{"↓"}</Kbd> navigate
        </span>
        <span>
          <Kbd>{"↵"}</Kbd> open
        </span>
      </div>
    </div>
  );
  if (inline) return box;
  return (
    <div className="az-cmdk-backdrop" onClick={onClose}>
      {box}
    </div>
  );
}
