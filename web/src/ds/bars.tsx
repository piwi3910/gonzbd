import type { ReactNode } from "react";
import { t } from "../i18n/index.ts";
import { cx, type Styled } from "./util.ts";

// Bar and heatmap charts the Azrty bundle has no component for. They follow
// the Statistics artboard: plain flex and grid boxes coloured with the chart
// tokens, so they share the LineChart's grid, axis labels and both themes.

const chartColor = (i: number) => `var(--az-chart-${(i % 6) + 1})`;

export interface StackedBarsProps extends Styled {
  /** One entry per bar: its tooltip and one value per series, bottom series first. */
  bars: { tip?: string; values: number[] }[];
  /** Colours of the series; defaults to the chart tokens. */
  colors?: string[];
  height?: number;
  /** Labels under the axis, spread evenly. */
  labels?: ReactNode[];
  label?: string;
}

/** Stacked columns, one per bucket, the series stacked from the bottom. */
export function StackedBars({
  bars,
  colors = [],
  height = 220,
  labels = [],
  label = t("ds.bars.stacked"),
  className = "",
  style,
}: StackedBarsProps) {
  const max = Math.max(
    1,
    ...bars.map((b) => b.values.reduce((a, v) => a + v, 0)),
  );
  const k = Math.max(0, ...bars.map((b) => b.values.length));
  return (
    <div className={className} style={style}>
      <div
        role="img"
        aria-label={label}
        style={{
          display: "flex",
          alignItems: "flex-end",
          gap: 4,
          height,
          borderBottom: "1px solid var(--az-border)",
          paddingTop: 8,
          boxSizing: "border-box",
        }}
      >
        {bars.map((b, i) => (
          <div
            key={i}
            title={b.tip}
            style={{
              flex: "1 1 0",
              minWidth: 0,
              display: "flex",
              flexDirection: "column-reverse",
              justifyContent: "flex-start",
              height: "100%",
              gap: 1,
            }}
          >
            {Array.from({ length: k }, (_, s) => {
              const v = b.values[s] ?? 0;
              if (v <= 0) return null;
              const top = b.values.slice(s + 1).every((x) => !(x > 0));
              return (
                <div
                  key={s}
                  style={{
                    height: `${(v / max) * 100}%`,
                    minHeight: 1,
                    background: colors[s] ?? chartColor(s),
                    borderRadius: top ? "2px 2px 0 0" : undefined,
                  }}
                />
              );
            })}
          </div>
        ))}
      </div>
      {labels.length > 0 && (
        <div className="az-chart__x" style={{ marginTop: 0 }}>
          {labels.map((l, i) => (
            <span key={i}>{l}</span>
          ))}
        </div>
      )}
    </div>
  );
}

const monoLabel = {
  fontFamily: "var(--az-font-mono)",
  fontSize: 10,
  color: "var(--az-muted)",
} as const;

export interface HistogramProps extends Styled {
  bars: { label: ReactNode; value: number }[];
  height?: number;
  color?: string;
  label?: string;
}

/** A bar per bucket, its count above and its label below. */
export function Histogram({
  bars,
  height = 140,
  color = "var(--az-brand-sky)",
  label = t("ds.bars.histogram"),
  className = "",
  style,
}: HistogramProps) {
  const max = Math.max(1, ...bars.map((b) => b.value));
  // Room above the tallest bar for its count.
  const room = height - 22;
  return (
    <div
      className={cx("gz-histogram", className)}
      style={{ display: "flex", flexDirection: "column", gap: 6, ...style }}
    >
      <div
        role="img"
        aria-label={label}
        style={{ display: "flex", alignItems: "flex-end", gap: 6, height }}
      >
        {bars.map((b, i) => (
          <div
            key={i}
            style={{
              flex: "1 1 0",
              minWidth: 0,
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              justifyContent: "flex-end",
              gap: 6,
              height: "100%",
            }}
          >
            <span style={monoLabel}>{b.value}</span>
            <div
              style={{
                width: "100%",
                height: Math.round((b.value / max) * room),
                minHeight: b.value > 0 ? 2 : 0,
                background: color,
                borderRadius: "3px 3px 0 0",
              }}
            />
          </div>
        ))}
      </div>
      <div style={{ display: "flex", gap: 6 }} aria-hidden="true">
        {bars.map((b, i) => (
          <span
            key={i}
            style={{
              ...monoLabel,
              flex: "1 1 0",
              minWidth: 0,
              textAlign: "center",
            }}
          >
            {b.label}
          </span>
        ))}
      </div>
    </div>
  );
}

export interface HeatmapProps extends Styled {
  rows: string[];
  /** One row per label; each cell is a value, or null for none. */
  cells: (number | null)[][];
  /** Tooltip of a cell. */
  tip?: (row: number, col: number, value: number | null) => string;
  /** Labels under the columns, spread evenly. */
  labels?: ReactNode[];
  label?: string;
}

/** A grid of mint cells whose opacity follows the value relative to the largest. */
export function Heatmap({
  rows,
  cells,
  tip,
  labels = [],
  label = t("ds.bars.heatmap"),
  className = "",
  style,
}: HeatmapProps) {
  const cols = Math.max(1, ...cells.map((r) => r.length));
  const max = Math.max(0, ...cells.flatMap((r) => r.map((v) => v ?? 0)));
  return (
    <div className={className} style={style}>
      <div
        role="img"
        aria-label={label}
        style={{
          display: "grid",
          gridTemplateColumns: `36px repeat(${cols}, minmax(0, 1fr))`,
          gap: 3,
          alignItems: "center",
        }}
      >
        {rows.map((r, ri) => (
          <HeatRow
            key={r}
            name={r}
            cells={cells[ri] ?? []}
            cols={cols}
            max={max}
            tip={tip ? (c, v) => tip(ri, c, v) : undefined}
          />
        ))}
      </div>
      {labels.length > 0 && (
        <div
          className="az-chart__x"
          style={{ paddingLeft: 39, marginTop: 6 }}
          aria-hidden="true"
        >
          {labels.map((l, i) => (
            <span key={i}>{l}</span>
          ))}
        </div>
      )}
    </div>
  );
}

function HeatRow({
  name,
  cells,
  cols,
  max,
  tip,
}: {
  name: string;
  cells: (number | null)[];
  cols: number;
  max: number;
  tip?: (col: number, value: number | null) => string;
}) {
  return (
    <>
      <span style={monoLabel}>{name}</span>
      {Array.from({ length: cols }, (_, c) => {
        const v = cells[c] ?? null;
        // Idle hours keep a faint cell so the grid stays readable.
        const o = v == null || max <= 0 ? 0.08 : 0.15 + 0.85 * (v / max);
        return (
          <div
            key={c}
            title={tip?.(c, v)}
            style={{
              height: 18,
              borderRadius: 3,
              background: "var(--az-brand-mint)",
              opacity: o.toFixed(2),
            }}
          />
        );
      })}
    </>
  );
}
