import type { MouseEvent, ReactNode } from "react";
import { Fragment } from "react";
import { Icon } from "./Icon.tsx";
import type { Styled } from "./util.ts";

export interface Crumb {
  label: ReactNode;
  href?: string;
  onClick?: (e: MouseEvent<HTMLAnchorElement>) => void;
}

export function Breadcrumbs({
  items = [],
  className = "",
  style,
}: { items?: (Crumb | string)[] } & Styled) {
  return (
    <nav
      className={`az-crumbs-nav ${className}`.trim()}
      aria-label="Breadcrumb"
      style={style}
    >
      {items.map((it, i) => {
        const last = i === items.length - 1;
        const c: Crumb = typeof it === "string" ? { label: it } : it;
        return (
          <Fragment key={i}>
            {i > 0 && <Icon name="chevron-right" size={12} />}
            {last ? (
              <span aria-current="page">{c.label}</span>
            ) : (
              <a href={c.href || "#"} onClick={c.onClick}>
                {c.label}
              </a>
            )}
          </Fragment>
        );
      })}
    </nav>
  );
}

const CALLOUT_ICONS = {
  note: "info",
  tip: "lightbulb",
  warning: "triangle-alert",
  danger: "octagon-alert",
};

export interface CalloutProps extends Styled {
  kind?: keyof typeof CALLOUT_ICONS;
  title?: ReactNode;
  icon?: string;
  children?: ReactNode;
}

export function Callout({
  kind = "note",
  title,
  children,
  icon,
  className = "",
  style,
}: CalloutProps) {
  return (
    <div
      className={`az-callout az-callout--${kind}${className ? " " + className : ""}`}
      role="note"
      style={style}
    >
      <Icon name={icon || CALLOUT_ICONS[kind]} size={16} />
      <div className="az-callout__body">
        {title && <span className="az-callout__title">{title}</span>}
        <div>{children}</div>
      </div>
    </div>
  );
}

export function Kbd({
  children,
  keys,
  className = "",
  style,
}: { children?: ReactNode; keys?: string[] } & Styled) {
  if (keys)
    return (
      <span className={`az-kbd-combo ${className}`.trim()} style={style}>
        {keys.map((k) => (
          <kbd key={k} className="az-kbd">
            {k}
          </kbd>
        ))}
      </span>
    );
  return (
    <kbd className={`az-kbd ${className}`.trim()} style={style}>
      {children}
    </kbd>
  );
}
