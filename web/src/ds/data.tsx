import { useState, type ReactNode } from "react";
import { t } from "../i18n/index.ts";
import { IconButton } from "./actions.tsx";
import { Icon } from "./Icon.tsx";
import { cx, type Styled } from "./util.ts";

export interface LegendItem {
  label: ReactNode;
  value?: ReactNode;
  color?: string;
}

export function ChartLegend({
  items = [],
  className = "",
  style,
}: { items?: LegendItem[] } & Styled) {
  return (
    <div className={`az-legend ${className}`.trim()} style={style}>
      {items.map((it, i) => (
        <span key={i} className="az-legend__item">
          <span
            className="az-legend__swatch"
            style={{
              background: it.color || "var(--az-chart-" + (i + 1) + ")",
            }}
          />
          {it.label}
          {it.value != null && (
            <span className="az-legend__value">{it.value}</span>
          )}
        </span>
      ))}
    </div>
  );
}

export interface CodeBlockProps extends Styled {
  code?: string;
  title?: ReactNode;
  copyable?: boolean;
  maxHeight?: number | string;
}

export function CodeBlock({
  code = "",
  title,
  copyable = true,
  maxHeight,
  className = "",
  style,
}: CodeBlockProps) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    if (navigator.clipboard)
      navigator.clipboard.writeText(code).catch(() => undefined);
    setCopied(true);
    setTimeout(() => setCopied(false), 1400);
  };
  return (
    <div className={`az-code ${className}`.trim()} style={style}>
      {(title || copyable) && (
        <div className="az-code__head">
          <span>{title}</span>
          {copyable && (
            <IconButton
              icon={copied ? "check" : "copy"}
              label={copied ? t("common.copied") : t("common.copy")}
              size={14}
              onClick={copy}
            />
          )}
        </div>
      )}
      {/* A scrolling block must take focus, so the keyboard can scroll it. */}
      <pre style={{ maxHeight }} tabIndex={maxHeight ? 0 : undefined}>
        {code}
      </pre>
    </div>
  );
}

/** Runs of consecutive points that have a value; a null ends a run. */
function runs(data: (number | null)[]): { i: number; v: number }[][] {
  const out: { i: number; v: number }[][] = [];
  let cur: { i: number; v: number }[] | null = null;
  data.forEach((v, i) => {
    if (v == null) {
      cur = null;
      return;
    }
    if (!cur) out.push((cur = []));
    cur.push({ i, v });
  });
  return out;
}

/** A single point has no length: draw it as a zero-length segment, which a round cap shows as a dot. */
const polyline = (pts: string[]) =>
  pts.length === 1 ? pts[0] + " " + pts[0] : pts.join(" ");

export interface ChartSeries {
  /** null is a gap: the line breaks there. */
  data: (number | null)[];
  color?: string;
}

export interface LineChartProps extends Styled {
  series?: ChartSeries[];
  labels?: ReactNode[];
  height?: number;
  yTicks?: number;
  format?: (v: number) => string;
  area?: boolean;
  /** Accessible description of the chart. */
  label?: string;
}

export function LineChart({
  series = [],
  labels = [],
  height = 160,
  yTicks = 4,
  format = (v) => String(v),
  area = true,
  label,
  className = "",
  style,
}: LineChartProps) {
  const all = series
    .flatMap((s) => s.data)
    .filter((v): v is number => v != null);
  const max = Math.max(1, ...all) * 1.1;
  const n = Math.max(2, ...series.map((s) => s.data.length));
  const x = (i: number) => (i / (n - 1)) * 100;
  const y = (v: number) => height - (v / max) * height;
  const ticks = Array.from(
    { length: yTicks + 1 },
    (_, i) => (max * (yTicks - i)) / yTicks,
  );
  return (
    <div className={`az-chart ${className}`.trim()} style={style}>
      <div className="az-chart__scale" style={{ height }}>
        {ticks.map((t, i) => (
          <span key={i} style={{ top: (y(t) / height) * 100 + "%" }}>
            {format(Math.round(t))}
          </span>
        ))}
      </div>
      <svg
        viewBox={"0 0 100 " + height}
        preserveAspectRatio="none"
        style={{ width: "100%", height, display: "block", overflow: "visible" }}
        role="img"
        aria-label={label ?? t("ds.data.chart")}
      >
        {ticks.map((t, i) => (
          <line
            key={i}
            x1="0"
            x2="100"
            y1={y(t)}
            y2={y(t)}
            strokeWidth="1"
            vectorEffect="non-scaling-stroke"
            strokeDasharray={i === yTicks ? undefined : "2 4"}
            style={{ stroke: "var(--az-border)" }}
          />
        ))}
        {series.map((s, si) => {
          const c = s.color || "var(--az-chart-" + (si + 1) + ")";
          const segs = runs(s.data).map((r) =>
            r.map((p) => x(p.i) + "," + y(p.v)),
          );
          return (
            <g key={si}>
              {area &&
                si === 0 &&
                runs(s.data).map((r, k) => (
                  <polygon
                    key={k}
                    points={
                      x(r[0]!.i) +
                      "," +
                      height +
                      " " +
                      segs[k]!.join(" ") +
                      " " +
                      x(r[r.length - 1]!.i) +
                      "," +
                      height
                    }
                    style={{ fill: c, opacity: 0.12 }}
                  />
                ))}
              {segs.map((pts, k) => (
                <polyline
                  key={k}
                  points={polyline(pts)}
                  fill="none"
                  strokeWidth="2"
                  strokeLinejoin="round"
                  strokeLinecap="round"
                  vectorEffect="non-scaling-stroke"
                  style={{ stroke: c }}
                />
              ))}
            </g>
          );
        })}
      </svg>
      {labels.length > 0 && (
        <div className="az-chart__x">
          {labels.map((l, i) => (
            <span key={i}>{l}</span>
          ))}
        </div>
      )}
    </div>
  );
}

const METER_TONES: Record<string, string> = {
  mint: "var(--az-brand-mint)",
  sky: "var(--az-brand-sky)",
  "sky-light": "var(--az-sky-light)",
  warn: "var(--az-warn)",
  bad: "var(--az-bad)",
};

export interface MeterProps extends Styled {
  value?: number;
  max?: number;
  segments?: { value: number; tone?: string }[];
  tone?: "mint" | "sky" | "sky-light" | "warn" | "bad" | "auto";
  label?: string;
  valueLabel?: ReactNode;
  size?: "md" | "lg";
}

export function Meter({
  value = 0,
  max = 100,
  segments,
  tone = "mint",
  label,
  valueLabel,
  size = "md",
  className = "",
  style,
}: MeterProps) {
  const segs: { value: number; tone?: string }[] = segments || [
    { value, tone },
  ];
  const base = tone === "auto" ? "mint" : tone;
  const auto = value / max >= 0.9 ? "bad" : value / max >= 0.75 ? "warn" : base;
  return (
    <div
      className={(
        `az-meter${size === "lg" ? " az-meter--lg " : " "}` + className
      ).trim()}
      style={style}
    >
      {(label || valueLabel) && (
        <div className="az-meter__head">
          <span>{label}</span>
          {valueLabel && <span className="az-meter__value">{valueLabel}</span>}
        </div>
      )}
      <div
        className="az-meter__track"
        role="meter"
        aria-valuenow={value}
        aria-valuemin={0}
        aria-valuemax={max}
        aria-label={label ?? t("ds.data.meter")}
      >
        {segs.map((s, i) => (
          <span
            key={i}
            className="az-meter__bar"
            style={{
              width: Math.max(0, Math.min(100, (s.value / max) * 100)) + "%",
              background:
                METER_TONES[
                  segments ? (s.tone ?? "mint") : tone === "auto" ? auto : base
                ] ?? s.tone,
            }}
          />
        ))}
      </div>
    </div>
  );
}

export interface SparklineProps extends Styled {
  data?: (number | null)[];
  color?: string;
  height?: number;
  fill?: boolean;
}

export function Sparkline({
  data = [],
  color = "var(--az-brand-mint)",
  height = 45,
  fill = true,
  className = "",
  style,
}: SparklineProps) {
  const known = data.filter((v): v is number => v != null);
  if (data.length < 2 || known.length === 0)
    return <div className={className} style={{ height, ...style }} />;
  const max = Math.max(...known);
  const min = Math.min(...known);
  const span = max - min || 1;
  const segs = runs(data).map((r) =>
    r.map(
      (p) =>
        (p.i / (data.length - 1)) * 100 +
        "," +
        (height - 2 - ((p.v - min) / span) * (height - 4)),
    ),
  );
  return (
    <svg
      className={className}
      viewBox={"0 0 100 " + height}
      preserveAspectRatio="none"
      style={{
        width: "100%",
        height,
        display: "block",
        overflow: "visible",
        ...style,
      }}
      aria-hidden="true"
    >
      {segs.map((pts, k) => {
        const first = pts[0]!.split(",")[0];
        const last = pts[pts.length - 1]!.split(",")[0];
        return (
          <g key={k}>
            {fill && (
              <polygon
                points={
                  first +
                  "," +
                  height +
                  " " +
                  pts.join(" ") +
                  " " +
                  last +
                  "," +
                  height
                }
                style={{ fill: color, opacity: 0.14 }}
              />
            )}
            <polyline
              points={polyline(pts)}
              fill="none"
              strokeWidth="1.75"
              strokeLinejoin="round"
              strokeLinecap="round"
              vectorEffect="non-scaling-stroke"
              style={{ stroke: color }}
            />
          </g>
        );
      })}
    </svg>
  );
}

export interface StatCardProps extends Styled {
  label: ReactNode;
  value: ReactNode;
  unit?: ReactNode;
  icon?: string;
  sub?: ReactNode;
  delta?: { value: ReactNode; direction?: "up" | "down" };
  trend?: (number | null)[];
  trendColor?: string;
}

export function StatCard({
  label,
  value,
  unit,
  icon,
  sub,
  delta,
  trend,
  trendColor,
  className = "",
  style,
}: StatCardProps) {
  return (
    <div className={cx("az-card az-stat", className)} style={style}>
      <div className="az-stat__head">
        <span>{label}</span>
        {icon && <Icon name={icon} size={15} />}
      </div>
      <div className="az-stat__value">
        {value}
        {unit && <span className="az-stat__unit">{unit}</span>}
      </div>
      {(sub || delta) && (
        <div className="az-stat__sub">
          {delta && (
            <span className={"az-stat__delta--" + (delta.direction || "up")}>
              {delta.value}
            </span>
          )}
          {sub && <span>{sub}</span>}
        </div>
      )}
      {trend && (
        <div className="az-stat__spark">
          <Sparkline data={trend} color={trendColor} height={36} />
        </div>
      )}
    </div>
  );
}
