import { api } from "../api/client.ts";
import { formatNumber } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";

export type ForecastClass = "likely" | "doubtful" | "unlikely" | "unknown";

/** One thing a forecast rests on: a code and its figures, so it can be put in any language. */
export interface ForecastReason {
  code: string;
  severity: "info" | "warn" | "bad";
  params?: Record<string, number | string>;
}

/** GET /api/v1/jobs/check-health items and GET /api/v1/jobs/{id}/forecast. */
export interface Forecast {
  class: ForecastClass;
  reasons: ForecastReason[];
  sampled: number;
  missing_share: number | null;
  par2_coverage: number;
  /** The volume names give no block counts: the coverage is not known, not zero. */
  par2_unknown?: boolean;
  age_days: number | null;
  age_rate: number | null;
  created_at: string;
}

/** The forecast of a job in the queue list: its class and the first (worst) reason. */
export interface QueueForecast {
  class: ForecastClass;
  reason: ForecastReason | null;
}

export interface ForecastRecord extends Forecast {
  job_id: string;
  outcome: "" | "completed" | "failed" | "cancelled";
  finished_at: string | null;
}

export const CLASS_TONE: Record<
  ForecastClass,
  "good" | "warn" | "bad" | "neutral"
> = {
  likely: "good",
  doubtful: "warn",
  unlikely: "bad",
  unknown: "neutral",
};

/** The class as the long label of a badge. */
// i18n: forecast.class.*
export const classLabel = (c: ForecastClass): string =>
  t(`forecast.class.${c}`);

/** The class as the short label of a table row. */
// i18n: forecast.classShort.*
export const classShort = (c: ForecastClass): string =>
  t(`forecast.classShort.${c}`);

/** "9 years", "3 months", "12 days". */
export function ageText(days: number): string {
  if (days >= 730)
    return t("forecast.age.years", { count: Math.round(days / 365) });
  if (days >= 60)
    return t("forecast.age.months", { count: Math.round(days / 30) });
  return t("forecast.age.days", { count: days });
}

type ReasonKey = Extract<MessageKey, `forecast.reason.${string}`>;
const say = t as unknown as (
  key: string,
  params?: Record<string, string | number>,
) => string;

/** A reason as the sentence the screen shows; a code this version does not know shows as it is. */
export function reasonText(r: ForecastReason): string {
  // i18n: forecast.reason.*
  const key = `forecast.reason.${r.code}`;
  if (!(key in en)) return r.code;
  const p: Record<string, string | number> = {};
  for (const [k, v] of Object.entries(r.params ?? {})) {
    if (k === "age_days" && typeof v === "number") p.age = ageText(v);
    else if (k.endsWith("_pct") && typeof v === "number")
      p[k] = formatNumber(v, { maximumFractionDigits: 1 });
    else p[k] = v;
  }
  return say(key as ReasonKey, p);
}

export const fetchJobForecast = (id: string) =>
  api<{ forecast: ForecastRecord | null }>(
    `/api/v1/jobs/${encodeURIComponent(id)}/forecast`,
  ).then((r) => r.forecast);
