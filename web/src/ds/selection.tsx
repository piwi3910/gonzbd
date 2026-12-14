import { useState, type ReactNode } from "react";
import { t } from "../i18n/index.ts";
import { Icon } from "./Icon.tsx";
import { cx, type Styled } from "./util.ts";

function pageList(page: number, count: number): (number | string)[] {
  if (count <= 7) return Array.from({ length: count }, (_, i) => i + 1);
  const set = [1, page - 1, page, page + 1, count].filter(
    (p) => p >= 1 && p <= count,
  );
  const uniq = [...new Set(set)].sort((a, b) => a - b);
  const out: (number | string)[] = [];
  uniq.forEach((p, i) => {
    const prev = uniq[i - 1];
    if (i && prev !== undefined && p - prev > 1) out.push("gap" + p);
    out.push(p);
  });
  return out;
}

export interface PaginationProps extends Styled {
  page?: number;
  pageCount?: number;
  onChange?: (page: number) => void;
  total?: number;
  pageSize?: number;
}

export function Pagination({
  page = 1,
  pageCount = 1,
  onChange,
  total,
  pageSize,
  className = "",
  style,
}: PaginationProps) {
  const go = (p: number) => onChange?.(Math.min(pageCount, Math.max(1, p)));
  const from = total != null && pageSize ? (page - 1) * pageSize + 1 : null;
  const to =
    from != null && total != null && pageSize
      ? Math.min(total, page * pageSize)
      : null;
  return (
    <nav
      className={`az-pager ${className}`.trim()}
      aria-label={t("ds.selection.pagination")}
      style={style}
    >
      <span className="az-pager__range">
        {from != null
          ? t("ds.selection.range", { from, to: to ?? 0, total: total ?? 0 })
          : t("ds.selection.page", { page, count: pageCount })}
      </span>
      <div className="az-pager__pages">
        <button
          type="button"
          className="az-pager__btn"
          disabled={page <= 1}
          onClick={() => go(page - 1)}
          aria-label={t("ds.selection.previous")}
        >
          <Icon name="chevron-left" size={15} />
        </button>
        {pageList(page, pageCount).map((p) =>
          typeof p === "string" ? (
            <span key={p} className="az-pager__gap">
              {"…"}
            </span>
          ) : (
            <button
              type="button"
              key={p}
              className={
                "az-pager__btn" + (p === page ? " az-pager__btn--active" : "")
              }
              aria-current={p === page ? "page" : undefined}
              onClick={() => go(p)}
            >
              {p}
            </button>
          ),
        )}
        <button
          type="button"
          className="az-pager__btn"
          disabled={page >= pageCount}
          onClick={() => go(page + 1)}
          aria-label={t("ds.selection.next")}
        >
          <Icon name="chevron-right" size={15} />
        </button>
      </div>
    </nav>
  );
}

export interface SegmentOption {
  value: string;
  label: ReactNode;
  icon?: string;
}

export interface SegmentedControlProps extends Styled {
  options?: (SegmentOption | string)[];
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  mono?: boolean;
  block?: boolean;
  "aria-label"?: string;
}

export function SegmentedControl({
  options = [],
  value,
  defaultValue,
  onChange,
  mono,
  block,
  className = "",
  style,
  "aria-label": ariaLabel,
}: SegmentedControlProps) {
  const opts: SegmentOption[] = options.map((o) =>
    typeof o === "string" ? { value: o, label: o } : o,
  );
  const [inner, setInner] = useState(defaultValue ?? opts[0]?.value);
  const cur = value != null ? value : inner;
  return (
    <div
      className={cx(
        "az-seg",
        mono && "az-seg--mono",
        block && "az-seg--block",
        className,
      )}
      role="radiogroup"
      aria-label={ariaLabel}
      style={style}
    >
      {opts.map((o) => (
        <button
          type="button"
          key={o.value}
          role="radio"
          aria-checked={o.value === cur}
          className={
            "az-seg__item" + (o.value === cur ? " az-seg__item--active" : "")
          }
          onClick={() => {
            setInner(o.value);
            onChange?.(o.value);
          }}
        >
          {o.icon && <Icon name={o.icon} size={14} />}
          {o.label}
        </button>
      ))}
    </div>
  );
}

export interface Step {
  label: ReactNode;
  description?: ReactNode;
}

export function Stepper({
  steps = [],
  current = 0,
  className = "",
  style,
}: { steps?: (Step | string)[]; current?: number } & Styled) {
  return (
    <ol className={`az-stepper ${className}`.trim()} style={style}>
      {steps.map((s, i) => {
        const st: Step = typeof s === "string" ? { label: s } : s;
        const state = i < current ? "done" : i === current ? "current" : "todo";
        return (
          <li
            key={i}
            className={"az-step az-step--" + state}
            aria-current={state === "current" ? "step" : undefined}
          >
            <span className="az-step__bar" />
            <span className="az-step__head">
              <span className="az-step__num">
                {state === "done" ? <Icon name="check" size={11} /> : i + 1}
              </span>
              <span className="az-step__label">{st.label}</span>
            </span>
            {st.description && (
              <span className="az-step__desc">{st.description}</span>
            )}
          </li>
        );
      })}
    </ol>
  );
}
