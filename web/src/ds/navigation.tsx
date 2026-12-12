import { Fragment, useState, type ReactNode } from "react";
import { Avatar } from "./identity.tsx";
import { IconButton } from "./actions.tsx";
import { Icon } from "./Icon.tsx";
import { Select } from "./forms.tsx";
import { cx, type Styled } from "./util.ts";

export interface NavItem {
  id: string;
  label: ReactNode;
  icon: string;
  badge?: ReactNode;
  /** When set the item renders as a link instead of a button. */
  href?: string;
}

export interface SidebarProps extends Styled {
  items?: NavItem[];
  active?: string;
  onSelect?: (id: string) => void;
  /** Brand block at the top; the design places the product logo here. */
  brand?: ReactNode;
  workspace?: string;
  workspaces?: string[];
  onWorkspaceChange?: (w: string) => void;
  workspaceLabel?: string;
  status?: ReactNode;
  user?: { name: string; role?: ReactNode };
  onSignOut?: () => void;
}

export function Sidebar({
  items = [],
  active,
  onSelect,
  brand,
  workspace,
  workspaces = [],
  onWorkspaceChange,
  workspaceLabel = "Tenant",
  status = "Connected to control plane",
  user,
  onSignOut,
  className = "",
  style,
}: SidebarProps) {
  return (
    <aside className={`az-sidebar ${className}`.trim()} style={style}>
      <div className="az-sidebar__brand">{brand}</div>
      {workspaces.length > 0 && (
        <div className="az-sidebar__workspace">
          <span className="az-eyebrow">{workspaceLabel}</span>
          <Select
            size="sm"
            aria-label={workspaceLabel}
            value={workspace}
            options={workspaces}
            onChange={(e) => onWorkspaceChange?.(e.target.value)}
          />
        </div>
      )}
      <nav className="az-nav" aria-label="Primary">
        {items.map((it) => {
          const cls = cx(
            "az-nav__item",
            it.id === active && "az-nav__item--active",
          );
          const inner = (
            <>
              <Icon name={it.icon} size={17} />
              <span>{it.label}</span>
              {it.badge != null && (
                <span className="az-nav__badge">{it.badge}</span>
              )}
            </>
          );
          return it.href ? (
            <a
              key={it.id}
              href={it.href}
              className={cls}
              aria-current={it.id === active ? "page" : undefined}
              onClick={() => onSelect?.(it.id)}
            >
              {inner}
            </a>
          ) : (
            <button
              key={it.id}
              type="button"
              className={cls}
              aria-current={it.id === active ? "page" : undefined}
              onClick={() => onSelect?.(it.id)}
            >
              {inner}
            </button>
          );
        })}
      </nav>
      <div className="az-sidebar__foot">
        {status && (
          <div className="az-connected">
            <span className="az-dot az-dot--pulse" />
            {status}
          </div>
        )}
        {user && (
          <div className="az-profile">
            <Avatar name={user.name} size={32} />
            <span className="az-profile__meta">
              <b>{user.name}</b>
              <small>{user.role}</small>
            </span>
            <IconButton
              icon="log-out"
              label="Sign out"
              size={15}
              onClick={onSignOut}
            />
          </div>
        )}
      </div>
    </aside>
  );
}

export interface TabItem {
  id: string;
  label: ReactNode;
  count?: ReactNode;
}

export interface TabsProps extends Styled {
  items?: TabItem[];
  value?: string;
  defaultValue?: string;
  onChange?: (id: string) => void;
}

export function Tabs({
  items = [],
  value,
  defaultValue,
  onChange,
  className = "",
  style,
}: TabsProps) {
  const [inner, setInner] = useState(defaultValue ?? items[0]?.id);
  const active = value != null ? value : inner;
  return (
    <div className={`az-tabs ${className}`.trim()} role="tablist" style={style}>
      {items.map((it) => (
        <button
          key={it.id}
          type="button"
          role="tab"
          aria-selected={it.id === active}
          className={"az-tab" + (it.id === active ? " az-tab--active" : "")}
          onClick={() => {
            setInner(it.id);
            onChange?.(it.id);
          }}
        >
          {it.label}
          {it.count != null && (
            <span className="az-tab__count">{it.count}</span>
          )}
        </button>
      ))}
    </div>
  );
}

export interface TopbarProps extends Styled {
  crumbs?: ReactNode[];
  live?: boolean;
  children?: ReactNode;
}

export function Topbar({
  crumbs = [],
  live = true,
  children,
  className = "",
  style,
}: TopbarProps) {
  return (
    <header className={`az-topbar ${className}`.trim()} style={style}>
      <nav className="az-crumbs" aria-label="Breadcrumb">
        {crumbs.map((c, i) => (
          <Fragment key={i}>
            {i > 0 && <Icon name="chevron-right" size={12} />}
            {i === crumbs.length - 1 ? <b>{c}</b> : <span>{c}</span>}
          </Fragment>
        ))}
      </nav>
      <div className="az-topbar__right">
        {live && (
          <span className="az-live">
            <span className="az-dot az-dot--pulse" />
            LIVE
          </span>
        )}
        {children}
      </div>
    </header>
  );
}
