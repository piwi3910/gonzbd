import type { ReactNode } from "react";
import { Icon } from "./Icon.tsx";
import type { Styled } from "./util.ts";

const ALERT_ICONS = {
  info: "info",
  good: "circle-check",
  warn: "triangle-alert",
  bad: "circle-x",
};

export interface AlertProps extends Styled {
  tone?: keyof typeof ALERT_ICONS;
  title?: ReactNode;
  icon?: string;
  action?: ReactNode;
  children?: ReactNode;
}

export function Alert({
  tone = "info",
  title,
  children,
  icon,
  action,
  className = "",
  style,
}: AlertProps) {
  return (
    <div
      className={`az-alert az-alert--${tone} ${className}`.trim()}
      role={tone === "bad" ? "alert" : "status"}
      style={style}
    >
      <Icon name={icon || ALERT_ICONS[tone]} size={16} />
      <div className="az-alert__body">
        {title && <span className="az-alert__title">{title}</span>}
        {children && <span>{children}</span>}
      </div>
      {action && <div className="az-alert__action">{action}</div>}
    </div>
  );
}

export interface BadgeProps extends Styled {
  tone?:
    "neutral" | "good" | "warn" | "bad" | "info" | "outline" | (string & {});
  dot?: boolean;
  icon?: string;
  children?: ReactNode;
}

export function Badge({
  tone = "neutral",
  dot,
  icon,
  children,
  className = "",
  style,
}: BadgeProps) {
  return (
    <span
      className={`az-badge az-badge--${tone} ${className}`.trim()}
      style={style}
    >
      {dot && <span className="az-badge__dot" />}
      {icon && <Icon name={icon} size={11} />}
      {children}
    </span>
  );
}

export interface EmptyStateProps extends Styled {
  icon?: string;
  title: ReactNode;
  description?: ReactNode;
  action?: ReactNode;
}

export function EmptyState({
  icon = "inbox",
  title,
  description,
  action,
  className = "",
  style,
}: EmptyStateProps) {
  return (
    <div className={`az-empty ${className}`.trim()} style={style}>
      <Icon name={icon} size={28} />
      <h3 className="az-empty__title">{title}</h3>
      {description && <p className="az-empty__text">{description}</p>}
      {action && <div className="az-empty__action">{action}</div>}
    </div>
  );
}
