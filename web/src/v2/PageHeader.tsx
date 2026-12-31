import { Fragment, type ReactNode } from "react";
import { Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

export interface HeaderCrumb {
  label: string;
  /** A hash address ("#/downloads"); the last crumb, the page itself, has none. */
  href?: string;
}

export interface PageHeaderProps {
  /** The trail above the title; the last entry is the page. Left out, no trail is drawn. */
  crumbs?: HeaderCrumb[];
  title: ReactNode;
  /** One line of context under the title. */
  sub?: ReactNode;
  /** Buttons at the right of the title. */
  actions?: ReactNode;
}

/** The head of a v2 page: breadcrumbs, the title, a line of context and the page's actions. */
export function PageHeader({ crumbs, title, sub, actions }: PageHeaderProps) {
  return (
    <header className="gz2-head">
      <div className="gz2-head__text">
        {crumbs && crumbs.length > 0 && (
          <nav
            className="gz2-crumbs"
            aria-label={t("ds.navigation.breadcrumb")}
          >
            <ol>
              {crumbs.map((c, i) => {
                const last = i === crumbs.length - 1;
                return (
                  <Fragment key={i}>
                    <li>
                      {c.href && !last ? (
                        <a href={c.href}>{c.label}</a>
                      ) : (
                        <span aria-current={last ? "page" : undefined}>
                          {c.label}
                        </span>
                      )}
                      {!last && <Icon name="chevron-right" size={12} />}
                    </li>
                  </Fragment>
                );
              })}
            </ol>
          </nav>
        )}
        <h1>{title}</h1>
        {sub && <p className="gz2-head__sub">{sub}</p>}
      </div>
      {actions && <div className="gz2-head__actions">{actions}</div>}
    </header>
  );
}
