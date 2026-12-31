import type { ReactNode } from "react";
import { Icon } from "../ds/index.ts";

export interface FilterOption {
  value: string;
  label: ReactNode;
  icon?: string;
  /** How many items match; shown after the label. */
  count?: number;
}

interface Common {
  options: FilterOption[];
  /** What the bar filters, for a screen reader ("Protocol"). */
  label: string;
}

export type FilterBarProps =
  | (Common & {
      multiple?: false;
      value: string;
      onChange: (value: string) => void;
    })
  | (Common & {
      multiple: true;
      value: string[];
      onChange: (value: string[]) => void;
    });

/**
 * A bar of toggle chips: one chosen at a time (a protocol, "All" first) or several (`multiple`). Each
 * chip is a button with aria-pressed, so keyboard and screen reader work without a custom widget.
 */
export function FilterBar(props: FilterBarProps) {
  const { options, label } = props;
  const on = (v: string) =>
    props.multiple ? props.value.includes(v) : props.value === v;
  const pick = (v: string) => {
    if (!props.multiple) return props.onChange(v);
    props.onChange(
      props.value.includes(v)
        ? props.value.filter((x) => x !== v)
        : [...props.value, v],
    );
  };
  return (
    <div className="gz2-filters" role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          className="gz2-chip"
          aria-pressed={on(o.value)}
          onClick={() => pick(o.value)}
        >
          {o.icon && <Icon name={o.icon} size={13} />}
          {o.label}
          {o.count != null && (
            <span className="gz2-chip__count">{o.count}</span>
          )}
        </button>
      ))}
    </div>
  );
}
