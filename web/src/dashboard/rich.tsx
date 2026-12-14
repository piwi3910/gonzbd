import { Fragment, type ReactNode } from "react";

const MARK = "\u0001";

/**
 * A translated sentence with elements (a bold figure, a link) in it. The
 * message is formatted with a marker for each part and the markers are then
 * replaced by the parts, so the whole sentence stays one message and the word
 * order is the translator's: `rich((p) => t("key", p), { rate: <b>1</b> })`.
 */
export function rich<K extends string>(
  render: (marked: Record<K, string>) => string,
  parts: Record<K, ReactNode>,
): ReactNode {
  const marked = {} as Record<K, string>;
  for (const k of Object.keys(parts) as K[]) marked[k] = `${MARK}${k}${MARK}`;
  return render(marked)
    .split(new RegExp(`${MARK}([^${MARK}]+)${MARK}`))
    .map((piece, i) =>
      i % 2 === 0 ? piece : <Fragment key={i}>{parts[piece as K]}</Fragment>,
    );
}
