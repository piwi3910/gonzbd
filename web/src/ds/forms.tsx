import type {
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
  TextareaHTMLAttributes,
} from "react";
import { Icon } from "./Icon.tsx";
import { cx, fieldId, type Styled } from "./util.ts";

interface FieldProps extends Styled {
  label?: ReactNode;
  hint?: ReactNode;
  error?: ReactNode;
}

export interface InputProps
  extends
    Omit<
      InputHTMLAttributes<HTMLInputElement>,
      "size" | "className" | "style" | "label"
    >,
    FieldProps {
  icon?: string;
  mono?: boolean;
  size?: "sm" | "md";
  /** A control drawn inside the field at its right edge (a Browse button). */
  trailing?: ReactNode;
}

export function Input({
  label,
  hint,
  error,
  icon,
  mono,
  size,
  trailing,
  id,
  className = "",
  style,
  ...rest
}: InputProps) {
  const iid = fieldId(id, label);
  return (
    <div
      className={cx("az-field", !!error && "az-field--error", className)}
      style={style}
    >
      {label && (
        <label className="az-field__label" htmlFor={iid}>
          {label}
        </label>
      )}
      <span
        className={cx(
          "az-input-wrap",
          !!icon && "az-input-wrap--icon",
          !!trailing && "az-input-wrap--trail",
        )}
      >
        {icon && <Icon name={icon} size={15} />}
        <input
          id={iid}
          className={
            "az-input" +
            (mono ? " az-input--mono" : "") +
            (size === "sm" ? " az-input--sm" : "")
          }
          aria-invalid={error ? "true" : undefined}
          aria-describedby={error || hint ? `${iid}-hint` : undefined}
          {...rest}
        />
        {trailing}
      </span>
      {(error || hint) && (
        <span id={`${iid}-hint`} className="az-field__hint">
          {error || hint}
        </span>
      )}
    </div>
  );
}

export interface SelectOption {
  value: string;
  label: ReactNode;
}

export interface SelectProps
  extends
    Omit<
      SelectHTMLAttributes<HTMLSelectElement>,
      "size" | "className" | "style" | "label"
    >,
    FieldProps {
  options?: (SelectOption | string)[];
  size?: "sm" | "md";
}

export function Select({
  label,
  hint,
  error,
  options = [],
  size,
  id,
  className = "",
  style,
  ...rest
}: SelectProps) {
  const iid = fieldId(id, label);
  const opts: SelectOption[] = options.map((o) =>
    typeof o === "string" ? { value: o, label: o } : o,
  );
  return (
    <div
      className={cx("az-field", !!error && "az-field--error", className)}
      style={style}
    >
      {label && (
        <label className="az-field__label" htmlFor={iid}>
          {label}
        </label>
      )}
      <span className="az-input-wrap az-select-wrap">
        <select
          id={iid}
          className={
            "az-input az-select" + (size === "sm" ? " az-input--sm" : "")
          }
          aria-invalid={error ? "true" : undefined}
          aria-describedby={error || hint ? `${iid}-hint` : undefined}
          {...rest}
        >
          {opts.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
        <Icon name="chevron-down" size={15} className="az-select__chev" />
      </span>
      {(error || hint) && (
        <span id={`${iid}-hint`} className="az-field__hint">
          {error || hint}
        </span>
      )}
    </div>
  );
}

export interface TextareaProps
  extends
    Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, "className" | "style">,
    FieldProps {
  mono?: boolean;
}

export function Textarea({
  label,
  hint,
  error,
  mono,
  rows = 4,
  id,
  className = "",
  style,
  ...rest
}: TextareaProps) {
  const tid = fieldId(id, label);
  return (
    <div
      className={cx("az-field", !!error && "az-field--error", className)}
      style={style}
    >
      {label && (
        <label className="az-field__label" htmlFor={tid}>
          {label}
        </label>
      )}
      <textarea
        id={tid}
        rows={rows}
        className={"az-input az-textarea" + (mono ? " az-input--mono" : "")}
        aria-invalid={error ? "true" : undefined}
        {...rest}
      />
      {(error || hint) && (
        <span className="az-field__hint">{error || hint}</span>
      )}
    </div>
  );
}
