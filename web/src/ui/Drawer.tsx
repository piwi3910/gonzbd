import {
  useEffect,
  useId,
  useRef,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import { t } from "../i18n/index.ts";

interface Props {
  title: string;
  onClose: () => void;
  children: ReactNode;
}

const FOCUSABLE =
  "button:not([disabled]), input:not([disabled]), select:not([disabled]), summary, [tabindex='0']";

/**
 * Side panel in the page: a modal dialog docked to the right. Focus moves in,
 * Tab stays inside, Escape and the close button leave, and focus returns to
 * the control that opened it.
 */
export function Drawer({ title, onClose, children }: Props) {
  const titleId = useId();
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const opener = document.activeElement as HTMLElement | null;
    ref.current?.querySelector<HTMLElement>("[data-initial]")?.focus();
    return () => opener?.focus?.();
  }, []);

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      e.stopPropagation();
      onClose();
      return;
    }
    if (e.key !== "Tab" || !ref.current) return;
    const items = [...ref.current.querySelectorAll<HTMLElement>(FOCUSABLE)];
    if (items.length === 0) return;
    const first = items[0]!;
    const last = items[items.length - 1]!;
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  }

  return (
    <div className="backdrop drawer-backdrop" onKeyDown={onKeyDown}>
      <div
        ref={ref}
        className="drawer"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
      >
        <div className="drawer-head">
          <h2 id={titleId}>{title}</h2>
          <button type="button" data-initial onClick={onClose}>
            {t("common.close")}
          </button>
        </div>
        <div className="drawer-body">{children}</div>
      </div>
    </div>
  );
}
