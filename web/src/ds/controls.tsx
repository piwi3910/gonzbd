import {
  useEffect,
  useRef,
  useState,
  type InputHTMLAttributes,
  type ReactNode,
} from "react";
import { Icon } from "./Icon.tsx";
import { cx, type Styled } from "./util.ts";

interface CheckLike
  extends
    Omit<
      InputHTMLAttributes<HTMLInputElement>,
      "style" | "className" | "label"
    >,
    Styled {
  label?: ReactNode;
  hint?: ReactNode;
}

function CheckText({ label, hint }: { label?: ReactNode; hint?: ReactNode }) {
  if (!label && !hint) return null;
  return (
    <span className="az-check__text">
      {label && <span className="az-check__label">{label}</span>}
      {hint && <span className="az-check__hint">{hint}</span>}
    </span>
  );
}

export function Checkbox({
  label,
  hint,
  indeterminate,
  disabled,
  className = "",
  style,
  ...rest
}: CheckLike & { indeterminate?: boolean }) {
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = !!indeterminate;
  }, [indeterminate]);
  return (
    <label
      className={cx("az-check", disabled && "az-check--disabled", className)}
      style={style}
    >
      <input
        ref={ref}
        type="checkbox"
        className="az-check__input"
        disabled={disabled}
        {...rest}
      />
      <span className="az-check__box">
        <Icon name={indeterminate ? "minus" : "check"} size={12} />
      </span>
      <CheckText label={label} hint={hint} />
    </label>
  );
}

export function Radio({
  label,
  hint,
  disabled,
  className = "",
  style,
  ...rest
}: CheckLike) {
  return (
    <label
      className={cx("az-check", disabled && "az-check--disabled", className)}
      style={style}
    >
      <input
        type="radio"
        className="az-check__input"
        disabled={disabled}
        {...rest}
      />
      <span className="az-check__box az-check__box--radio" />
      <CheckText label={label} hint={hint} />
    </label>
  );
}

export interface RadioOption {
  value: string;
  label?: ReactNode;
  hint?: ReactNode;
  disabled?: boolean;
}

export interface RadioGroupProps extends Styled {
  label?: ReactNode;
  name?: string;
  options?: (RadioOption | string)[];
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  row?: boolean;
}

export function RadioGroup({
  label,
  name,
  options = [],
  value,
  defaultValue,
  onChange,
  row,
  className = "",
  style,
}: RadioGroupProps) {
  const first = options[0];
  const [inner, setInner] = useState(
    defaultValue ??
      (first === undefined
        ? undefined
        : typeof first === "string"
          ? first
          : first.value),
  );
  const cur = value !== undefined ? value : inner;
  return (
    <fieldset
      className={cx("az-radio-group", row && "az-radio-group--row", className)}
      style={style}
    >
      {label && <legend className="az-radio-group__legend">{label}</legend>}
      {options.map((o) => {
        const opt: RadioOption =
          typeof o === "string" ? { value: o, label: o } : o;
        return (
          <Radio
            key={opt.value}
            name={name}
            value={opt.value}
            label={opt.label}
            hint={opt.hint}
            disabled={opt.disabled}
            checked={cur === opt.value}
            onChange={() => {
              setInner(opt.value);
              onChange?.(opt.value);
            }}
          />
        );
      })}
    </fieldset>
  );
}

export function Switch({
  label,
  hint,
  labelPosition = "start",
  disabled,
  className = "",
  style,
  ...rest
}: CheckLike & { labelPosition?: "start" | "end" }) {
  return (
    <label
      className={cx(
        "az-check az-check--switch",
        labelPosition === "end" && "az-check--end",
        disabled && "az-check--disabled",
        className,
      )}
      style={style}
    >
      <input
        type="checkbox"
        role="switch"
        className="az-check__input"
        disabled={disabled}
        {...rest}
      />
      <span className="az-switch__track" />
      <CheckText label={label} hint={hint} />
    </label>
  );
}
