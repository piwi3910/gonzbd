import type { ReactNode } from "react";
import { cx, type Styled } from "./util.ts";

const AV_STATUS = {
  online: "var(--az-good)",
  busy: "var(--az-warn)",
  offline: "var(--az-faint)",
};

export interface AvatarProps extends Styled {
  name?: string;
  src?: string;
  size?: number;
  tone?: "neutral" | "pillar" | (string & {});
  status?: keyof typeof AV_STATUS;
}

export function Avatar({
  name = "",
  src,
  size = 32,
  tone = "neutral",
  status,
  className = "",
  style,
}: AvatarProps) {
  const initials = name
    .split(/\s+/)
    .filter(Boolean)
    .map((p) => p[0])
    .slice(0, 2)
    .join("")
    .toUpperCase();
  return (
    <span
      className={cx("az-av", tone !== "neutral" && "az-av--" + tone, className)}
      style={{
        width: size,
        height: size,
        fontSize: Math.round(size * 0.36),
        ...style,
      }}
      title={name}
      aria-label={name}
      role="img"
    >
      {src ? <img src={src} alt="" /> : initials}
      {status && (
        <span
          className="az-av__status"
          style={{ background: AV_STATUS[status] }}
        />
      )}
    </span>
  );
}

export function AvatarGroup({
  people = [],
  max = 4,
  size = 28,
  className = "",
  style,
}: {
  people?: (string | AvatarProps)[];
  max?: number;
  size?: number;
} & Styled) {
  const shown = people.slice(0, max);
  const rest = people.length - shown.length;
  return (
    <span className={`az-av-group ${className}`.trim()} style={style}>
      {shown.map((p, i) => (
        <Avatar
          key={i}
          size={size}
          {...(typeof p === "string" ? { name: p } : p)}
        />
      ))}
      {rest > 0 && (
        <span
          className="az-av az-av--more"
          style={{
            width: size,
            height: size,
            fontSize: Math.round(size * 0.34),
          }}
        >
          +{rest}
        </span>
      )}
    </span>
  );
}

/** Design-system brand lockup: emblem plus wordmark. */
export function ProductLogo({
  name,
  sub,
  tagline,
  pillar,
  emblem,
  emblemLight,
  layout = "stacked",
  size = 160,
  className = "",
  style,
}: {
  name: string;
  sub?: string;
  tagline?: ReactNode;
  pillar?: string;
  emblem?: string;
  emblemLight?: string;
  layout?: "stacked" | "horizontal" | "icon";
  size?: number;
} & Styled) {
  const label = [name, sub].filter(Boolean).join(" ");
  const em = emblem ? (
    <>
      <img className="az-plogo__em az-plogo__em--dark" src={emblem} alt="" />
      <img
        className="az-plogo__em az-plogo__em--light"
        src={emblemLight || emblem}
        alt=""
      />
    </>
  ) : (
    <span className="az-plogo__ph">Emblem</span>
  );
  return (
    <span
      className={
        "az-plogo az-plogo--" + layout + (className ? " " + className : "")
      }
      data-pillar={pillar}
      role="img"
      aria-label={label}
      style={{ ["--az-plogo-size" as string]: size + "px", ...style }}
    >
      {em}
      {layout !== "icon" && (
        <span className="az-plogo__text">
          <span className="az-plogo__name">{name}</span>
          {sub && (
            <span className="az-plogo__sub">
              <span className="az-plogo__subtext">{sub}</span>
            </span>
          )}
          {tagline && layout === "stacked" && (
            <span className="az-plogo__tag">{tagline}</span>
          )}
        </span>
      )}
    </span>
  );
}
