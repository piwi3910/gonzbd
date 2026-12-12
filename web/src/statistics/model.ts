import type { StatsSeries, StatsVolume } from "../api/types.ts";

/** Ranges of the picker: the days they span and the bucket that suits them. */
export const RANGES = [
  { value: "7d", days: 7, bucket: "day", label: "7 days" },
  { value: "30d", days: 30, bucket: "day", label: "30 days" },
  { value: "90d", days: 90, bucket: "week", label: "90 days" },
  { value: "1y", days: 365, bucket: "week", label: "365 days" },
  { value: "All", days: 0, bucket: "month", label: "" },
] as const;

export type RangeValue = (typeof RANGES)[number]["value"];

const pad = (n: number) => String(n).padStart(2, "0");

/** A local date as YYYY-MM-DD. */
export const dayString = (d: Date) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** The from and to days of a range ending today. "All" is everything kept: 13 months. */
export function rangeBounds(range: RangeValue, now = new Date()) {
  const r = RANGES.find((x) => x.value === range) ?? RANGES[1];
  const from = new Date(now);
  if (r.days === 0) from.setMonth(from.getMonth() - 13);
  else from.setDate(from.getDate() - (r.days - 1));
  return { from: dayString(from), to: dayString(now), bucket: r.bucket };
}

const MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

const parts = (day: string) => {
  const [y = 0, m = 1, d = 1] = day.split("-").map(Number);
  return { y, m: m - 1, d };
};

/** "12 Nov" for a day or week, "Nov 2026" for a month bucket. */
export function bucketLabel(
  day: string,
  bucket: StatsVolume["bucket"],
): string {
  const { y, m, d } = parts(day);
  return bucket === "month" ? `${MONTHS[m]} ${y}` : `${d} ${MONTHS[m]}`;
}

/** A date such as "18 Feb 2027". */
export function longDate(day: string): string {
  const { y, m, d } = parts(day);
  return `${d} ${MONTHS[m]} ${y}`;
}

/** Up to five labels spread over the buckets, first to last. */
export function axisLabels(
  buckets: string[],
  bucket: StatsVolume["bucket"],
): string[] {
  const n = buckets.length;
  if (n === 0) return [];
  const k = Math.min(5, n);
  return Array.from({ length: k }, (_, i) =>
    bucketLabel(
      buckets[k === 1 ? 0 : Math.round((i * (n - 1)) / (k - 1))]!,
      bucket,
    ),
  );
}

/** Failure reason codes (internal/stats) as the sentence the screen shows, and the meter tone. */
export const REASONS: Record<
  string,
  { label: string; tone: "bad" | "warn" | "sky" }
> = {
  missing_articles: { label: "Too many missing articles", tone: "bad" },
  password: { label: "Archive password wrong or missing", tone: "bad" },
  nzb_fetch: { label: "NZB fetch failed", tone: "warn" },
  no_space: { label: "Out of disk space", tone: "warn" },
  repair_failed: { label: "Repair failed", tone: "bad" },
  extract_failed: { label: "Extraction failed", tone: "bad" },
  interrupted: { label: "Interrupted by a restart", tone: "warn" },
  cancelled: { label: "Cancelled", tone: "sky" },
  other: { label: "Other reasons", tone: "warn" },
};

/** The label of a duration bucket: "<2", "2–5", "1–2 h", ">6 h". */
export function durationLabel(min: number, max: number | null): string {
  const hours = (m: number) => `${m / 60}`;
  if (max == null) return min >= 60 ? `>${hours(min)} h` : `>${min}`;
  if (min === 0) return `<${max}`;
  if (min >= 60) return `${hours(min)}–${hours(max)} h`;
  return `${min}–${max}`;
}

/** Folds the smallest series into "Other" so a chart keeps to the colours of the palette. */
export function limitSeries(series: StatsSeries[], keep = 5): StatsSeries[] {
  if (series.length <= keep + 1) return series;
  const rest = series.slice(keep);
  const values = rest[0]!.values.map((_, i) =>
    rest.reduce((a, s) => a + (s.values[i] ?? 0), 0),
  );
  return [
    ...series.slice(0, keep),
    {
      key: "\u0000other",
      label: "Other",
      values,
      total: values.reduce((a, v) => a + v, 0),
    },
  ];
}

/** Carries the last known value over gaps; leading gaps are zero. */
export function fillGaps(v: (number | null)[]): number[] {
  let last = 0;
  return v.map((x) => (last = x ?? last));
}

/** Splits "9.8 TiB" into its value and unit for a stat card. */
export function splitUnit(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return i < 0 ? [text, ""] : [text.slice(0, i), text.slice(i + 1)];
}

/** The volume series as CSV: a row per bucket, a column per series, in bytes. */
export function volumeCsv(v: StatsVolume): string {
  const q = (s: string) =>
    /[",\n]/.test(s) ? `"${s.replaceAll('"', '""')}"` : s;
  const head = [v.bucket, ...v.series.map((s) => q(s.label)), "total"].join(
    ",",
  );
  const rows = v.buckets.map((b, i) =>
    [b, ...v.series.map((s) => s.values[i] ?? 0), v.totals[i] ?? 0].join(","),
  );
  return [head, ...rows].join("\n") + "\n";
}
