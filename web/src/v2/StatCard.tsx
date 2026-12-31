import type { ReactNode } from "react";
import { Icon } from "../ds/index.ts";

export interface StatCardProps {
  label: ReactNode;
  value: ReactNode;
  /** The unit after the value: "MiB/s", "GB", "active". */
  unit?: ReactNode;
  /** The line under the value. */
  sub?: ReactNode;
  icon?: string;
  /** Colours the value: status only, never decoration. */
  tone?: "good" | "warn" | "bad";
  /** Makes the whole card a link. */
  href?: string;
  /** Draws the card's own border; inside a StatStrip the strip draws it. */
  card?: boolean;
}

/** A compact figure: label, value with its unit, and one line under it. */
export function StatCard({
  label,
  value,
  unit,
  sub,
  icon,
  tone,
  href,
  card,
}: StatCardProps) {
  const cls =
    "gz2-stat" +
    (tone ? ` gz2-stat--${tone}` : "") +
    (card ? " gz2-stat--card" : "");
  const body = (
    <>
      <span className="gz2-stat__label">
        {icon && <Icon name={icon} size={13} />}
        {label}
      </span>
      <span className="gz2-stat__value">
        {value}
        {unit != null && <span className="gz2-stat__unit">{unit}</span>}
      </span>
      {sub != null && <span className="gz2-stat__sub">{sub}</span>}
    </>
  );
  return href ? (
    <a className={cls} href={href}>
      {body}
    </a>
  ) : (
    <div className={cls}>{body}</div>
  );
}

/** A row of StatCards in one bordered card, as the top of the Overview. */
export function StatStrip({
  label,
  children,
}: {
  /** What the figures are, for a screen reader. */
  label?: string;
  children: ReactNode;
}) {
  return (
    <section className="gz2-strip" aria-label={label}>
      {children}
    </section>
  );
}
