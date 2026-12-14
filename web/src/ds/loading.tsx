import type { CSSProperties } from "react";
import { t } from "../i18n/index.ts";
import type { Styled } from "./util.ts";

export interface SkeletonProps extends Styled {
  width?: number | string;
  height?: number | string;
  circle?: boolean;
  /** Renders this many text lines; the last one is shorter. */
  lines?: number;
  gap?: number;
}

export function Skeleton({
  width = "100%",
  height = 12,
  circle,
  lines,
  gap = 8,
  className = "",
  style,
}: SkeletonProps) {
  if (lines) {
    return (
      <span
        className={`az-skel-lines ${className}`.trim()}
        style={{ gap, ...style }}
        aria-hidden="true"
      >
        {Array.from({ length: lines }, (_, i) => (
          <span
            key={i}
            className="az-skel"
            style={{ width: i === lines - 1 ? "60%" : "100%", height }}
          />
        ))}
      </span>
    );
  }
  return (
    <span
      className={
        "az-skel" +
        (circle ? " az-skel--circle" : "") +
        (className ? " " + className : "")
      }
      style={{ width, height: circle ? width : height, ...style }}
      aria-hidden="true"
    />
  );
}

export function Spinner({
  size = 16,
  label,
  className = "",
  style,
}: { size?: number; label?: string } & Styled) {
  const s = (
    <span
      className="az-spinner"
      style={
        {
          width: size,
          height: size,
          borderWidth: size >= 24 ? 3 : 2,
        } as CSSProperties
      }
      role="status"
      aria-label={label || t("ds.loading.spinner")}
    />
  );
  if (!label)
    return (
      <span className={className} style={{ display: "inline-flex", ...style }}>
        {s}
      </span>
    );
  return (
    <span className={`az-spinner-wrap ${className}`.trim()} style={style}>
      {s}
      {label}
    </span>
  );
}
