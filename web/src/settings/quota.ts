import { api } from "../api/client.ts";
import { t } from "../i18n/index.ts";

// Download allowance per user (GONZBD-242): the shapes of /api/v1/quotas and
// /api/v1/me/quota, and the words for a period.

export type QuotaPeriod = "day" | "week" | "month";

/** One account's allowance and use now. */
export interface Quota {
  user_id: number;
  username?: string;
  role?: string;
  period: QuotaPeriod;
  /** The allowance of one period in bytes; 0 is none. */
  bytes: number;
  /** Jobs of the account downloading at once; 0 is no limit. */
  max_jobs: number;
  weight: number;
  used: number;
  remaining: number | null;
  period_start: string;
  resets_at: string;
  lifted: boolean;
  held: boolean;
  days?: { day: string; bytes: number }[];
}

export interface QuotaList {
  timezone: string;
  users: Quota[];
}

export interface QuotaUpdate {
  period?: QuotaPeriod;
  bytes?: number;
  max_jobs?: number;
  weight?: number;
}

export const GB = 1_000_000_000;

export const fetchQuotas = () => api<QuotaList>("/api/v1/quotas");
export const fetchMyQuota = () => api<Quota>("/api/v1/me/quota");
export const putQuota = (id: number, body: QuotaUpdate) =>
  api<Quota>(`/api/v1/quotas/${id}`, { method: "PUT", body });
export const deleteQuota = (id: number) =>
  api<Quota>(`/api/v1/quotas/${id}`, { method: "DELETE" });
export const liftQuota = (id: number, lifted: boolean) =>
  api<Quota>(`/api/v1/quotas/${id}/lift`, {
    method: lifted ? "POST" : "DELETE",
  });

export function periodLabel(p: string): string {
  switch (p) {
    case "week":
      return t("settings.quota.period.week");
    case "month":
      return t("settings.quota.period.month");
    default:
      return t("settings.quota.period.day");
  }
}

/** "per day", "per week", "per month". */
export function perPeriod(p: string): string {
  switch (p) {
    case "week":
      return t("settings.quota.per.week");
    case "month":
      return t("settings.quota.per.month");
    default:
      return t("settings.quota.per.day");
  }
}

/** A typed number of gigabytes as bytes; null when it is not a number of 0 or more. */
export function parseGb(text: string): number | null {
  const s = text.trim().replace(",", ".");
  if (s === "") return 0;
  if (!/^\d+(\.\d+)?$/.test(s)) return null;
  return Math.round(Number(s) * GB);
}

export function gbText(bytes: number): string {
  if (bytes <= 0) return "";
  const g = bytes / GB;
  return Number.isInteger(g) ? String(g) : String(Math.round(g * 100) / 100);
}
