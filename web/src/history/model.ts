import type { DateRange } from "../ds/index.ts";
import type { HistoryFailure, HistoryJob } from "../api/types.ts";
import { formatBytes } from "../format.ts";

const DAY = 864e5;

export const startOfDay = (d: Date) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate());

/** An RFC 3339 instant without fractions, which is what the API reads. */
const instant = (d: Date) => d.toISOString().replace(/\.\d+Z$/, "Z");

/** The range as the API's from and to: local midnight to the last second of the local end day. */
export function rangeBounds(r: DateRange): { from: string; to: string } {
  const to = r.to ?? r.from;
  return {
    from: instant(startOfDay(r.from)),
    to: instant(
      new Date(
        new Date(to.getFullYear(), to.getMonth(), to.getDate() + 1).getTime() -
          1000,
      ),
    ),
  };
}

/** The last `days` days up to and including today. */
export function lastDays(days: number, now = new Date()): DateRange {
  const today = startOfDay(now);
  return { from: new Date(today.getTime() - (days - 1) * DAY), to: today };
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
export const dayLabel = (d: Date) => `${d.getDate()} ${MONTHS[d.getMonth()]}`;
const clock = (d: Date) =>
  `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;

/** "Today 14:58", "Yesterday 09:10", else "12 Nov 14:58". */
export function finishedText(iso: string, now = new Date()): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return "—";
  const diff = Math.round(
    (startOfDay(now).getTime() - startOfDay(d).getTime()) / DAY,
  );
  const day =
    diff === 0
      ? "Today"
      : diff === 1
        ? "Yesterday"
        : `${dayLabel(d)}${d.getFullYear() === now.getFullYear() ? "" : " " + d.getFullYear()}`;
  return `${day} ${clock(d)}`;
}

/** "11 m 02 s", "1 h 05 m", "48 s"; an em dash for nothing. */
export function tookText(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "—";
  const s = Math.round(seconds);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const pad = (n: number) => String(n).padStart(2, "0");
  if (h > 0) return `${h} h ${pad(m)} m`;
  if (m > 0) return `${m} m ${pad(s % 60)} s`;
  return `${s} s`;
}

/** "8.6 of 8.8 GiB": both figures in the unit of the total. */
export function downloadedText(done: number, total: number): string {
  const whole = formatBytes(total);
  const unit = whole.split(" ")[1] ?? "B";
  const at = ["B", "KiB", "MiB", "GiB", "TiB"].indexOf(unit);
  if (at <= 0) return `${Math.round(done)} of ${whole}`;
  const v = done / 1024 ** at;
  return `${v.toFixed(v >= 100 ? 0 : 1)} of ${whole}`;
}

export const tookOf = (j: HistoryJob) =>
  j.download_seconds + j.postprocess_seconds;

/** A span in the unit that suits it, split for the stat card ("14" and "min"). */
export function durationParts(seconds: number): {
  value: string;
  unit: string;
} {
  if (!Number.isFinite(seconds) || seconds <= 0)
    return { value: "—", unit: "" };
  if (seconds < 60) return { value: String(Math.round(seconds)), unit: "s" };
  if (seconds < 3600)
    return { value: String(Math.round(seconds / 60)), unit: "min" };
  return { value: (seconds / 3600).toFixed(1), unit: "h" };
}

export function shortDuration(seconds: number): string {
  const p = durationParts(seconds);
  return p.unit ? `${p.value} ${p.unit}` : p.value;
}

/** "9.8" and "TiB" from a byte count. */
export function bytesParts(n: number): { value: string; unit: string } {
  const [value = "0", unit = "B"] = formatBytes(n).split(" ");
  return { value, unit };
}

export const STAGE_LABEL: Record<HistoryFailure["stage"], string> = {
  fetch: "Fetch NZB",
  download: "Download",
  verify: "Verify",
  repair: "Repair",
  extract: "Extract",
  publish: "Publish",
};

/** The alert title for a failure code. */
export const FAILURE_TITLE: Record<HistoryFailure["code"], string> = {
  articles_missing: "Articles missing on every server",
  repair_insufficient: "Not enough repair data",
  password_required: "Password needed",
  encrypted_no_password: "No password opens the archive",
  unwanted_extension: "Unwanted file",
  no_space: "Out of disk space",
  fetch_failed: "The NZB could not be fetched",
  verify_failed: "Verification failed",
  extract_failed: "Extraction failed",
  publish_failed: "The output could not be published",
  interrupted: "Interrupted",
  past_retention: "Older than every server keeps",
  failed: "Failed",
};

/** The codes the failure reason filter offers, most common first. */
export const FAILURE_CODES = [
  "articles_missing",
  "repair_insufficient",
  "password_required",
  "encrypted_no_password",
  "unwanted_extension",
  "no_space",
  "fetch_failed",
  "verify_failed",
  "extract_failed",
  "publish_failed",
  "interrupted",
  "past_retention",
  "failed",
] as const satisfies readonly HistoryFailure["code"][];

export const OUTCOME_BADGE: Record<
  HistoryJob["outcome"],
  { tone: "good" | "bad" | "outline"; icon: string; label: string }
> = {
  completed: { tone: "good", icon: "circle-check", label: "Completed" },
  repaired: { tone: "good", icon: "wrench", label: "Repaired" },
  failed: { tone: "bad", icon: "circle-x", label: "Failed" },
  cancelled: { tone: "outline", icon: "x", label: "Cancelled" },
};

/** What the Output column says when there is no published path. */
export function outputText(j: HistoryJob): string {
  if (j.output_path) return j.output_path;
  return j.outcome === "cancelled" ? "files kept in incomplete" : "—";
}
