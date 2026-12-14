import { useId, useState, type ReactNode } from "react";
import { IconButton } from "./actions.tsx";
import { Icon } from "./Icon.tsx";
import { cx, type Styled } from "./util.ts";

const DRP_MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];
const drpDay = (d: Date) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate());
const drpFmt = (d: Date | null) =>
  d ? d.getDate() + " " + DRP_MONTHS[d.getMonth()] : "…";
const DRP_PRESETS: [string, number][] = [
  ["Last 24 hours", 1],
  ["Last 7 days", 7],
  ["Last 30 days", 30],
  ["Last 90 days", 90],
];
const DAY = 864e5;

export interface DateRange {
  from: Date;
  to: Date | null;
}

export interface DateRangePickerProps extends Styled {
  value?: DateRange;
  defaultValue?: DateRange;
  onChange?: (r: DateRange) => void;
  today?: Date | string | number;
  /** Forces the popover open (static renderings). */
  open?: boolean;
}

export function DateRangePicker({
  value,
  defaultValue,
  onChange,
  today: todayProp,
  open: forced,
  className = "",
  style,
}: DateRangePickerProps) {
  const today = drpDay(todayProp ? new Date(todayProp) : new Date());
  const init: DateRange = defaultValue || {
    from: new Date(today.getTime() - 6 * DAY),
    to: today,
  };
  const [inner, setInner] = useState<DateRange>(init);
  const range = value || inner;
  const [open, setOpen] = useState(false);
  const anchor = range.to ?? range.from;
  const [month, setMonth] = useState(
    new Date(anchor.getFullYear(), anchor.getMonth(), 1),
  );
  const [picking, setPicking] = useState<Date | null>(null);
  const isOpen = forced != null ? forced : open;
  const commit = (r: DateRange) => {
    setInner(r);
    onChange?.(r);
  };
  const pick = (d: Date) => {
    if (!picking) {
      setPicking(d);
      commit({ from: d, to: null });
    } else {
      const r =
        d < picking ? { from: d, to: picking } : { from: picking, to: d };
      setPicking(null);
      commit(r);
    }
  };
  const preset = (n: number) => {
    setPicking(null);
    commit({ from: new Date(today.getTime() - (n - 1) * DAY), to: today });
    setMonth(new Date(today.getFullYear(), today.getMonth(), 1));
  };
  const first = (month.getDay() + 6) % 7;
  const days = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
  const cells = Array.from({ length: first + days }, (_, i) =>
    i < first
      ? null
      : new Date(month.getFullYear(), month.getMonth(), i - first + 1),
  );
  const span = range.to
    ? Math.round((+range.to - +range.from) / DAY) + 1
    : null;
  return (
    <div className={`az-drp ${className}`.trim()} style={style}>
      <button
        type="button"
        className="az-drp__trigger"
        onClick={() => setOpen((o) => !o)}
      >
        <Icon name="calendar" size={14} />
        {drpFmt(range.from)} {"–"} {drpFmt(range.to)}
        <Icon name="chevron-down" size={14} />
      </button>
      {isOpen && (
        <div
          className={"az-drp__pop" + (forced ? " az-drp__pop--static" : "")}
          style={forced ? { position: "absolute" } : undefined}
        >
          <div className="az-drp__presets">
            {DRP_PRESETS.map(([l, n]) => (
              <button
                type="button"
                key={n}
                className={
                  "az-drp__preset" +
                  (span === n && range.to && +range.to === +today
                    ? " az-drp__preset--active"
                    : "")
                }
                onClick={() => preset(n)}
              >
                {l}
              </button>
            ))}
          </div>
          <div className="az-drp__cal">
            <div className="az-drp__head">
              <IconButton
                icon="chevron-left"
                label="Previous month"
                onClick={() =>
                  setMonth(
                    new Date(month.getFullYear(), month.getMonth() - 1, 1),
                  )
                }
              />
              <span>
                {DRP_MONTHS[month.getMonth()]} {month.getFullYear()}
              </span>
              <IconButton
                icon="chevron-right"
                label="Next month"
                onClick={() =>
                  setMonth(
                    new Date(month.getFullYear(), month.getMonth() + 1, 1),
                  )
                }
              />
            </div>
            <div className="az-drp__grid">
              {["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"].map((d) => (
                <span key={d} className="az-drp__dow">
                  {d}
                </span>
              ))}
              {cells.map((d, i) => {
                if (!d)
                  return (
                    <span key={i} className="az-drp__day az-drp__day--out" />
                  );
                const edge =
                  +d === +range.from || (range.to && +d === +range.to);
                const inR = range.to && d > range.from && d < range.to;
                return (
                  <button
                    type="button"
                    key={i}
                    className={cx(
                      "az-drp__day",
                      edge ? "az-drp__day--edge" : inR ? "az-drp__day--in" : "",
                      +d === +today && "az-drp__day--today",
                    )}
                    onClick={() => pick(d)}
                  >
                    {d.getDate()}
                  </button>
                );
              })}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export interface TagInputProps extends Styled {
  label?: ReactNode;
  hint?: ReactNode;
  /** Shown instead of the hint, and marks the field invalid. */
  error?: ReactNode;
  value?: string[];
  defaultValue?: string[];
  onChange?: (tags: string[]) => void;
  placeholder?: string;
  mono?: boolean;
  suggestions?: string[];
}

export function TagInput({
  label,
  hint,
  error,
  value,
  defaultValue = [],
  onChange,
  placeholder = "Add…",
  mono,
  suggestions = [],
  className = "",
  style,
}: TagInputProps) {
  const [inner, setInner] = useState<string[]>(defaultValue);
  const [text, setText] = useState("");
  const tags = value != null ? value : inner;
  const set = (t: string[]) => {
    setInner(t);
    onChange?.(t);
  };
  const add = (v: string) => {
    const s = v.trim();
    if (s && !tags.includes(s)) set([...tags, s]);
    setText("");
  };
  const listId = useId();
  return (
    <div
      className={cx("az-field", !!error && "az-field--error", className)}
      style={style}
    >
      {label && <span className="az-field__label">{label}</span>}
      <div
        className="az-tags"
        onClick={(e) => e.currentTarget.querySelector("input")?.focus()}
      >
        {tags.map((t) => (
          <span key={t} className={"az-tag" + (mono ? " az-tag--mono" : "")}>
            {t}
            <button
              type="button"
              className="az-tag__x"
              aria-label={"Remove " + t}
              onClick={() => set(tags.filter((x) => x !== t))}
            >
              <Icon name="x" size={12} />
            </button>
          </span>
        ))}
        <input
          className="az-tags__input"
          aria-label={typeof label === "string" ? label : "Add tag"}
          aria-invalid={error ? "true" : undefined}
          value={text}
          placeholder={tags.length ? "" : placeholder}
          list={suggestions.length ? listId : undefined}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" || e.key === ",") {
              e.preventDefault();
              add(text);
            } else if (e.key === "Backspace" && !text && tags.length)
              set(tags.slice(0, -1));
          }}
          onBlur={() => text && add(text)}
        />
        {suggestions.length > 0 && (
          <datalist id={listId}>
            {suggestions.map((s) => (
              <option key={s} value={s} />
            ))}
          </datalist>
        )}
      </div>
      {(error || hint) && (
        <span className="az-field__hint">{error || hint}</span>
      )}
    </div>
  );
}
