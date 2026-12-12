import type { ButtonHTMLAttributes, ReactNode } from "react";
import { Icon } from "./Icon.tsx";
import { cx } from "./util.ts";

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "ghost" | "danger" | (string & {});
  size?: "sm" | "md" | "lg";
  icon?: string;
  iconRight?: string;
  block?: boolean;
  children?: ReactNode;
}

export function Button({
  variant = "primary",
  size = "md",
  icon,
  iconRight,
  block,
  children,
  className = "",
  type = "button",
  ...rest
}: ButtonProps) {
  const cls = cx(
    "az-btn",
    "az-btn--" + variant,
    size !== "md" && "az-btn--" + size,
    block && "az-btn--block",
    !children && "az-btn--icon-only",
    className,
  );
  const is = size === "sm" ? 13 : size === "lg" ? 17 : 15;
  return (
    <button type={type} className={cls} {...rest}>
      {icon && <Icon name={icon} size={is} />}
      {children}
      {iconRight && <Icon name={iconRight} size={is} />}
    </button>
  );
}

export interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  icon: string;
  /** Accessible name and tooltip. */
  label: string;
  size?: number;
}

export function IconButton({
  icon,
  label,
  size = 16,
  className = "",
  type = "button",
  ...rest
}: IconButtonProps) {
  return (
    <button
      type={type}
      className={`az-iconbtn ${className}`.trim()}
      aria-label={label}
      title={label}
      {...rest}
    >
      <Icon name={icon} size={size} />
    </button>
  );
}
