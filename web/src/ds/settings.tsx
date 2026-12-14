import { Fragment, useState, type ReactNode } from "react";
import { t } from "../i18n/index.ts";
import { Icon } from "./Icon.tsx";
import { Tabs } from "./navigation.tsx";
import { cx, type Styled } from "./util.ts";

export interface SettingsNavItem {
  id: string;
  label: ReactNode;
  icon?: string;
  group?: string;
}

export interface SettingsLayoutProps extends Styled {
  items?: SettingsNavItem[];
  value?: string;
  defaultValue?: string;
  onChange?: (id: string) => void;
  variant?: "side" | "tabs";
  children?: ReactNode | ((active: string | undefined) => ReactNode);
}

export function SettingsLayout({
  items = [],
  value,
  defaultValue,
  onChange,
  variant = "side",
  children,
  className = "",
  style,
}: SettingsLayoutProps) {
  const [inner, setInner] = useState(defaultValue ?? items[0]?.id);
  const active = value != null ? value : inner;
  const select = (id: string) => {
    setInner(id);
    onChange?.(id);
  };
  const body = typeof children === "function" ? children(active) : children;
  if (variant === "tabs") {
    return (
      <div
        className={`az-settings az-settings--tabs ${className}`.trim()}
        style={style}
      >
        <Tabs items={items} value={active} onChange={select} />
        <div className="az-settings__body">{body}</div>
      </div>
    );
  }
  let lastGroup: string | undefined;
  return (
    <div className={`az-settings ${className}`.trim()} style={style}>
      <nav className="az-settings__nav" aria-label={t("ds.settings.nav")}>
        {items.map((it) => {
          const head =
            it.group && it.group !== lastGroup ? (
              <div className="az-settings__group">{it.group}</div>
            ) : null;
          lastGroup = it.group;
          return (
            <Fragment key={it.id}>
              {head}
              <button
                type="button"
                className={
                  "az-settings__item" +
                  (it.id === active ? " az-settings__item--active" : "")
                }
                aria-current={it.id === active ? "page" : undefined}
                onClick={() => select(it.id)}
              >
                {it.icon && <Icon name={it.icon} size={15} />}
                {it.label}
              </button>
            </Fragment>
          );
        })}
      </nav>
      <div className="az-settings__body">{body}</div>
    </div>
  );
}

export interface SettingsSectionProps extends Styled {
  title?: ReactNode;
  description?: ReactNode;
  children?: ReactNode;
  footer?: ReactNode;
  footerNote?: ReactNode;
  form?: boolean;
  danger?: boolean;
}

export function SettingsSection({
  title,
  description,
  children,
  footer,
  footerNote,
  form,
  danger,
  className = "",
  style,
}: SettingsSectionProps) {
  return (
    <section
      className={cx(
        "az-card az-set-section",
        danger && "az-set-section--danger",
        className,
      )}
      style={style}
    >
      {(title || description) && (
        <div className="az-set-section__head">
          {title && <h3 className="az-set-section__title">{title}</h3>}
          {description && <p className="az-set-section__desc">{description}</p>}
        </div>
      )}
      <div
        className={
          "az-set-section__body" + (form ? " az-set-section__body--form" : "")
        }
      >
        {children}
      </div>
      {footer && (
        <div className="az-set-section__foot">
          {footerNote && (
            <span className="az-set-section__foot-note">{footerNote}</span>
          )}
          {footer}
        </div>
      )}
    </section>
  );
}

export function SettingsRow({
  label,
  description,
  children,
  className = "",
  style,
}: {
  label: ReactNode;
  description?: ReactNode;
  children?: ReactNode;
} & Styled) {
  return (
    <div className={`az-set-row ${className}`.trim()} style={style}>
      <div className="az-set-row__text">
        <span className="az-set-row__label">{label}</span>
        {description && <span className="az-set-row__desc">{description}</span>}
      </div>
      {children && <div className="az-set-row__control">{children}</div>}
    </div>
  );
}
