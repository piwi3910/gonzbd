import type { CSSProperties, ReactNode } from "react";

type Span = 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12;

export interface GridProps {
  children: ReactNode;
  className?: string;
}

/** The twelve-column grid of a page: place Col children by how many columns they span. */
export function Grid({ children, className = "" }: GridProps) {
  return <div className={`gz2-grid ${className}`.trim()}>{children}</div>;
}

export interface ColProps {
  /** Columns on a wide screen (1280px and up). */
  span: Span;
  /** Columns from 768px to 1279px; by default a wide column takes the full row and a narrow one doubles. */
  md?: Span;
  /** Columns below 768px; by default the full row. */
  sm?: Span;
  className?: string;
  children?: ReactNode;
}

/** The span a Col takes on a medium screen when it says nothing: wide ones stack, narrow ones double. */
export const defaultMd = (span: Span): Span =>
  span > 6 ? 12 : ((span * 2) as Span);

/** One cell of the Grid. */
export function Col({ span, md, sm, className = "", children }: ColProps) {
  const style = {
    "--gz2-span": span,
    "--gz2-span-md": md ?? defaultMd(span),
    "--gz2-span-sm": sm ?? 12,
  } as CSSProperties;
  return (
    <div className={`gz2-col ${className}`.trim()} style={style}>
      {children}
    </div>
  );
}
