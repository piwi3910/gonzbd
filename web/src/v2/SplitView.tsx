import { useEffect, useRef, type ReactNode } from "react";
import { IconButton } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

export interface SplitViewProps {
  list: ReactNode;
  /** The right pane; null or left out closes it and the list takes the width. */
  detail?: ReactNode;
  /** Names the pane for a screen reader ("Job details"). */
  detailLabel: string;
  /** Called by the pane's close button and by Escape inside the pane. */
  onClose?: () => void;
}

/**
 * A list with a detail pane at its right, the layout of Downloads, Sources and History. Below 1100px
 * the pane replaces the list. Escape inside the pane closes it, and focus returns to the list.
 */
export function SplitView({
  list,
  detail,
  detailLabel,
  onClose,
}: SplitViewProps) {
  const open = detail != null && detail !== false;
  const pane = useRef<HTMLElement>(null);
  const wasOpen = useRef(false);
  useEffect(() => {
    if (wasOpen.current && !open) {
      // Focus goes back to the selected row, or the first thing of the list.
      const row = document.querySelector<HTMLElement>(
        '.gz2-split__list [aria-selected="true"], .gz2-split__list [tabindex="0"]',
      );
      row?.focus();
    }
    wasOpen.current = open;
  }, [open]);
  return (
    <div className={"gz2-split" + (open ? " gz2-split--open" : "")}>
      <div className="gz2-split__list">{list}</div>
      {open && (
        <aside
          ref={pane}
          className="gz2-split__detail"
          aria-label={detailLabel}
          onKeyDown={(e) => {
            if (e.key === "Escape" && onClose) {
              e.stopPropagation();
              onClose();
            }
          }}
        >
          {onClose && (
            <div className="gz2-split__bar">
              <IconButton
                icon="x"
                label={t("shell.v2.closeDetails")}
                onClick={onClose}
              />
            </div>
          )}
          {detail}
        </aside>
      )}
    </div>
  );
}
