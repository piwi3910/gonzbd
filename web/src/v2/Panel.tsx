import { useId, type ReactNode } from "react";

export interface PanelProps {
  title?: ReactNode;
  /** A line under the title ("MiB/s by protocol, last hour"). */
  subtitle?: ReactNode;
  /** Controls in the header: a range switch, a link, a button. */
  actions?: ReactNode;
  /** No padding around the content, for a table or a list that runs to the edges. */
  flush?: boolean;
  className?: string;
  children?: ReactNode;
}

/** A card with an optional header (title, subtitle, actions), the unit of every v2 page. */
export function Panel({
  title,
  subtitle,
  actions,
  flush,
  className = "",
  children,
}: PanelProps) {
  const id = useId();
  const head = title || subtitle || actions;
  return (
    <section
      className={`gz2-panel ${className}`.trim()}
      aria-labelledby={title ? id : undefined}
    >
      {head && (
        <div className="gz2-panel__head">
          <div>
            {title && (
              <h2 className="gz2-panel__title" id={id}>
                {title}
              </h2>
            )}
            {subtitle && <p className="gz2-panel__sub">{subtitle}</p>}
          </div>
          {actions && <div className="gz2-panel__actions">{actions}</div>}
        </div>
      )}
      <div
        className={"gz2-panel__body" + (flush ? " gz2-panel__body--flush" : "")}
      >
        {children}
      </div>
    </section>
  );
}
