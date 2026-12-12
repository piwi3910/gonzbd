import type { CSSProperties } from "react";
import type { Styled } from "./util.ts";

export interface IconProps extends Styled {
  /** Lucide icon name, e.g. "server". */
  name: string;
  size?: number;
  color?: string;
  /** Accessible name; without it the icon is decorative. */
  label?: string;
}

export function Icon({
  name,
  size = 16,
  color,
  className = "",
  style,
  label,
}: IconProps) {
  const css: CSSProperties = { fontSize: size, color, ...style };
  return (
    <i
      className={`icon-${name} az-icon ${className}`.trim()}
      style={css}
      aria-hidden={label ? undefined : "true"}
      aria-label={label}
      role={label ? "img" : undefined}
    />
  );
}
