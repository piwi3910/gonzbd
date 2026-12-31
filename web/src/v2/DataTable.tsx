import { useRef, type KeyboardEvent, type ReactNode } from "react";
import { Checkbox } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Density } from "../prefs/prefs.tsx";

export interface Column<T> {
  id: string;
  header: ReactNode;
  cell: (row: T) => ReactNode;
  /** A CSS width ("26%", "90px"); the table is fixed-layout when any column has one. */
  width?: string;
  align?: "start" | "end" | "center";
  /** Hide this column on a screen narrower than 1280px ("md") or 768px ("sm"). */
  hideBelow?: "md" | "sm";
}

export interface DataTableProps<T> {
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T) => string;
  /** The table's name for a screen reader. */
  label: string;
  /** The key of the row shown in the detail pane; it is drawn selected. */
  activeKey?: string | null;
  /** A row is activated by a click, Enter or Space. Given, rows are focusable. */
  onActivate?: (row: T) => void;
  /** Checkboxes: the keys chosen and how to change them. */
  selection?: {
    keys: ReadonlySet<string>;
    onChange: (keys: Set<string>) => void;
  };
  /** The name of a row for its checkbox ("Select {name}"). Needed with selection. */
  rowLabel?: (row: T) => string;
  /** Shown instead of the body when there are no rows. */
  empty?: ReactNode;
  /** Overrides the density of the page for this table. */
  density?: Density;
}

/**
 * A compact table: rows of at least 28px (36px at the comfortable density, 44px on a touch screen),
 * text of at least 12px, optional row selection and an activatable row with arrow-key movement. The
 * density follows data-density of the page; `density` pins it.
 */
export function DataTable<T>({
  columns,
  rows,
  rowKey,
  label,
  activeKey,
  onActivate,
  selection,
  rowLabel,
  empty,
  density,
}: DataTableProps<T>) {
  const body = useRef<HTMLTableSectionElement>(null);
  const fixed = columns.some((c) => c.width);
  const all =
    rows.length > 0 && rows.every((r) => selection?.keys.has(rowKey(r)));
  const some = !all && rows.some((r) => selection?.keys.has(rowKey(r)));

  const move = (e: KeyboardEvent<HTMLTableRowElement>, row: T) => {
    if (e.target !== e.currentTarget) return; // a control inside the row keeps its own keys
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onActivate?.(row);
      return;
    }
    const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
    if (!step) return;
    e.preventDefault();
    const list = [
      ...(body.current?.querySelectorAll<HTMLElement>("tr[tabindex]") ?? []),
    ];
    list[list.indexOf(e.currentTarget) + step]?.focus();
  };
  const toggle = (key: string) => {
    if (!selection) return;
    const next = new Set(selection.keys);
    if (!next.delete(key)) next.add(key);
    selection.onChange(next);
  };
  const cls = (c: Column<T>) =>
    [
      c.align === "end" ? "gz2-end" : c.align === "center" ? "gz2-center" : "",
      c.hideBelow ? `gz2-hide-${c.hideBelow}` : "",
    ]
      .filter(Boolean)
      .join(" ") || undefined;

  if (rows.length === 0 && empty) return <>{empty}</>;
  return (
    <div className="gz2-tablewrap">
      <table
        className={
          "gz2-table" +
          (onActivate ? " gz2-table--click" : "") +
          (density ? ` gz2-table--${density}` : "")
        }
        style={fixed ? { tableLayout: "fixed" } : undefined}
        aria-label={label}
      >
        <thead>
          <tr>
            {selection && (
              <th scope="col" className="gz2-select">
                <Checkbox
                  aria-label={t("shell.v2.selectAll")}
                  checked={all}
                  indeterminate={some}
                  onChange={() =>
                    selection.onChange(
                      all ? new Set() : new Set(rows.map(rowKey)),
                    )
                  }
                />
              </th>
            )}
            {columns.map((c) => (
              <th
                key={c.id}
                scope="col"
                className={cls(c)}
                style={c.width ? { width: c.width } : undefined}
              >
                {c.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody ref={body}>
          {rows.map((row) => {
            const key = rowKey(row);
            return (
              <tr
                key={key}
                tabIndex={onActivate ? 0 : undefined}
                aria-selected={
                  activeKey != null ? activeKey === key : undefined
                }
                onClick={onActivate ? () => onActivate(row) : undefined}
                onKeyDown={onActivate ? (e) => move(e, row) : undefined}
              >
                {selection && (
                  <td
                    className="gz2-select"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <Checkbox
                      aria-label={t("shell.v2.selectRow", {
                        name: rowLabel?.(row) ?? key,
                      })}
                      checked={selection.keys.has(key)}
                      onChange={() => toggle(key)}
                    />
                  </td>
                )}
                {columns.map((c) => (
                  <td key={c.id} className={cls(c)}>
                    {c.cell(row)}
                  </td>
                ))}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
