import type { ReactNode } from "react";

/** Eyebrow, title and one line of context, as at the top of every design screen. */
export function PageHead({
  eyebrow,
  title,
  sub,
  actions,
}: {
  eyebrow?: string;
  title: string;
  sub?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <div className="gz-pagehead">
      <div>
        {eyebrow && <span className="az-eyebrow gz-eyebrow">{eyebrow}</span>}
        <h1 className="gz-title">{title}</h1>
        {sub && <p className="gz-sub">{sub}</p>}
      </div>
      {actions && <div className="gz-pagehead__actions">{actions}</div>}
    </div>
  );
}
