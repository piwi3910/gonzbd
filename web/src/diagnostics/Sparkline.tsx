// A small SVG line chart without a chart library. Series are told apart by
// colour and by dash pattern, so the chart does not rely on colour alone, and
// the whole figure carries a text label with the latest values.

export interface Series {
  name: string;
  values: number[];
  /** CSS colour, usually a custom property. */
  color: string;
  dash?: string;
}

interface Props {
  series: Series[];
  /** Accessible description of what the chart shows, including current values. */
  label: string;
  width?: number;
  height?: number;
}

export function Sparkline({ series, label, width = 320, height = 64 }: Props) {
  const n = Math.max(0, ...series.map((s) => s.values.length));
  const peak = Math.max(1, ...series.flatMap((s) => s.values));
  const x = (i: number) => (n <= 1 ? width : (i / (n - 1)) * width);
  const y = (v: number) => height - 2 - (Math.max(v, 0) / peak) * (height - 4);
  return (
    <svg
      className="sparkline"
      viewBox={`0 0 ${width} ${height}`}
      role="img"
      aria-label={label}
      preserveAspectRatio="none"
    >
      <line
        x1="0"
        y1={height - 1}
        x2={width}
        y2={height - 1}
        stroke="var(--border)"
        strokeWidth="1"
      />
      {series.map((s) =>
        s.values.length > 1 ? (
          <polyline
            key={s.name}
            fill="none"
            stroke={s.color}
            strokeWidth="2"
            strokeDasharray={s.dash}
            vectorEffect="non-scaling-stroke"
            points={s.values
              .map((v, i) => `${x(i).toFixed(1)},${y(v).toFixed(1)}`)
              .join(" ")}
          />
        ) : null,
      )}
    </svg>
  );
}
