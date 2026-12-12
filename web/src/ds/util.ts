import type { CSSProperties } from "react";

/** Joins class names, skipping falsy parts. */
export const cx = (...parts: (string | false | null | undefined)[]): string =>
  parts.filter(Boolean).join(" ");

export interface Styled {
  className?: string;
  style?: CSSProperties;
}

/** Id derived from a label, as the design system does for form fields. */
export const fieldId = (
  id: string | undefined,
  label: unknown,
): string | undefined =>
  id ??
  (label
    ? "az-" +
      String(label)
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
    : undefined);
