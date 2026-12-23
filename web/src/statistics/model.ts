import type { StatsSeries, StatsVolume } from "../api/types.ts";
import { locale } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";

/** Ranges of the picker: the days they span and the bucket that suits them. */
export const RANGES = [
  { value: "7d", days: 7, bucket: "day" },
  { value: "30d", days: 30, bucket: "day" },
  { value: "90d", days: 90, bucket: "week" },
  { value: "1y", days: 365, bucket: "week" },
  { value: "All", days: 0, bucket: "month" },
] as const;

/** "7 days", "365 days"; nothing for "All". */
export function rangeSpan(range: RangeValue): string {
  const days = RANGES.find((r) => r.value === range)?.days ?? 0;
  return days === 0 ? "" : t("statistics.model.days", { count: days });
}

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

/** The short name of a month (0 to 11) in the language in force: "Nov". */
const monthName = (m: number) =>
  new Date(2000, m, 1).toLocaleDateString(locale(), { month: "short" });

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
  return bucket === "month" ? `${monthName(m)} ${y}` : `${d} ${monthName(m)}`;
}

/** A date such as "18 Feb 2027". */
export function longDate(day: string): string {
  const { y, m, d } = parts(day);
  return `${d} ${monthName(m)} ${y}`;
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

type ReasonKey = Extract<MessageKey, `statistics.reason.${string}`>;

const REASON_TONE: Record<string, "bad" | "warn" | "sky"> = {
  missing_articles: "bad",
  password: "bad",
  nzb_fetch: "warn",
  no_space: "warn",
  repair_failed: "bad",
  extract_failed: "bad",
  interrupted: "warn",
  cancelled: "sky",
  other: "warn",
};

/** A failure reason code (internal/stats) as the sentence the screen shows, and the meter tone. */
export function reasonInfo(reason: string): {
  label: string;
  tone: "bad" | "warn" | "sky";
} {
  // i18n: statistics.reason.*
  const key = `statistics.reason.${reason}`;
  return {
    label: key in en ? t(key as ReasonKey) : reason,
    tone: REASON_TONE[reason] ?? "warn",
  };
}

/** The label of a duration bucket: "<2", "2–5", "1–2 h", ">6 h". */
export function durationLabel(min: number, max: number | null): string {
  const hours = (m: number) => `${m / 60}`;
  if (max == null)
    return min >= 60
      ? t("statistics.model.overHours", { n: hours(min) })
      : `>${min}`;
  if (min === 0) return `<${max}`;
  if (min >= 60)
    return t("statistics.model.hoursRange", {
      from: hours(min),
      to: hours(max),
    });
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
      label: t("statistics.model.other"),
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

/** What a protocol (the source kind of a job) is called. */
export function protocolName(p: string): string {
  switch (p) {
    case "nzb":
      return t("statistics.protocol.name.nzb");
    case "http":
      return t("statistics.protocol.name.http");
    case "torrent":
      return t("statistics.protocol.name.torrent");
    case "remote":
      return t("statistics.protocol.name.remote");
    case "debrid":
      return t("statistics.protocol.name.debrid");
    default:
      return p;
  }
}
