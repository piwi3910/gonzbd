import type { DateRange } from "../ds/index.ts";
import type {
  FailureReason,
  HistoryFailure,
  HistoryJob,
  Protocol,
} from "../api/types.ts";
import {
  formatBytes,
  formatClock,
  formatFixed,
  formatNumber,
  locale,
} from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t } from "../i18n/index.ts";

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

/** "12 Nov": the day of the month and the short month name of the language in force. */
export const dayLabel = (d: Date) =>
  `${d.getDate()} ${d.toLocaleDateString(locale(), { month: "short" })}`;

/** "Today 14:58", "Yesterday 09:10", else "12 Nov 14:58". */
export function finishedText(iso: string, now = new Date()): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return "—";
  const diff = Math.round(
    (startOfDay(now).getTime() - startOfDay(d).getTime()) / DAY,
  );
  const time = formatClock(d);
  if (diff === 0) return t("history.model.finished.today", { time });
  if (diff === 1) return t("history.model.finished.yesterday", { time });
  const day = `${dayLabel(d)}${d.getFullYear() === now.getFullYear() ? "" : " " + d.getFullYear()}`;
  return t("history.model.finished.day", { day, time });
}

/** "11 m 02 s", "1 h 05 m", "48 s"; an em dash for nothing. */
export function tookText(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "—";
  const s = Math.round(seconds);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const pad = (n: number) => String(n).padStart(2, "0");
  if (h > 0) return t("history.model.took.hm", { h, m: pad(m) });
  if (m > 0) return t("history.model.took.ms", { m, s: pad(s % 60) });
  return t("history.model.took.s", { s });
}

/** "8.6 of 8.8 GiB": both figures in the unit of the total. */
export function downloadedText(done: number, total: number): string {
  const whole = formatBytes(total);
  const unit = whole.split(" ")[1] ?? "B";
  const at = ["B", "KiB", "MiB", "GiB", "TiB"].indexOf(unit);
  if (at <= 0)
    return t("history.model.downloadedOf", {
      done: formatNumber(Math.round(done)),
      total: whole,
    });
  const v = done / 1024 ** at;
  return t("history.model.downloadedOf", {
    done: formatFixed(v, v >= 100 ? 0 : 1),
    total: whole,
  });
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
  if (seconds < 60)
    return {
      value: String(Math.round(seconds)),
      unit: t("history.model.unit.s"),
    };
  if (seconds < 3600)
    return {
      value: String(Math.round(seconds / 60)),
      unit: t("history.model.unit.min"),
    };
  return {
    value: formatFixed(seconds / 3600, 1),
    unit: t("history.model.unit.h"),
  };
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

/** The name of the stage a job failed in, in the words of its protocol. */
export function stageLabel(
  stage: HistoryFailure["stage"],
  kind: Protocol = "nzb",
): string {
  switch (stage) {
    case "fetch":
      if (kind === "nzb") return t("history.model.stage.fetch");
      return kind === "torrent"
        ? t("history.model.stage.fetchTorrent")
        : t("history.model.stage.fetchSource");
    case "download":
      return t("history.model.stage.download");
    case "verify":
      if (kind === "torrent") return t("history.model.stage.verifyTorrent");
      return kind === "http"
        ? t("history.model.stage.verifyChecksum")
        : t("history.model.stage.verify");
    case "repair":
      return t("history.model.stage.repair");
    case "extract":
      return t("history.model.stage.extract");
    case "publish":
      return t("history.model.stage.publish");
  }
}

/**
 * The alert title for a failure code, in the words of the job's protocol where
 * the code means something else for it: a torrent that cannot be fetched is not
 * an NZB, a checksum is not a par2 verification. A code this interface does not
 * know (a newer server) gets the generic title; the server's own reason is shown
 * beside it.
 */
export function failureTitle(
  code: HistoryFailure["code"],
  kind: Protocol = "nzb",
): string {
  if (kind !== "nzb") {
    // i18n: history.failure.*.*
    const own = (
      {
        fetch_failed: kind === "torrent" ? "torrent" : "source",
        verify_failed: kind === "http" || kind === "torrent" ? kind : "",
        failed: kind,
      } as Record<string, string>
    )[code];
    const key = `history.failure.${code}.${own}`;
    if (own && key in en) return (t as (k: string) => string)(key);
  }
  // i18n: history.failure.*
  const key = `history.failure.${code}` as const;
  return key in en ? t(key) : t("history.failure.failed");
}

/** What the page says when post-processing cannot run again: the way back is to add the job again. */
export function rerunRefusal(kind: Protocol, text: string): string {
  switch (kind) {
    case "nzb":
      return t("history.details.cannotRerunBody", { text });
    case "torrent":
      return t("history.details.cannotRerunBody.torrent", { text });
    case "remote":
      return t("history.details.cannotRerunBody.remote", { text });
    default:
      return t("history.details.cannotRerunBody.link", { text });
  }
}

/** What a retry of a failed download does for a kind that is not Usenet; "" for Usenet. */
export function retryHint(kind: Protocol): string {
  switch (kind) {
    case "torrent":
      return t("history.details.retryHint.torrent");
    case "http":
      return t("history.details.retryHint.http");
    case "remote":
      return t("history.details.retryHint.remote");
    case "debrid":
      return t("history.details.retryHint.debrid");
    default:
      return "";
  }
}

/**
 * The translated text of a precise failure reason, chosen by its code with the
 * server's parameters. A code this interface does not know (a newer server)
 * shows the server's English text.
 */
export function reasonText(r: FailureReason): string {
  // i18n: history.reason.*.*
  const key = `history.reason.${r.code}` as const;
  if (!(key in en)) return r.text;
  const params: Record<string, string | number> = {};
  for (const [k, v] of Object.entries(r.params ?? {})) {
    if (typeof v === "number" || typeof v === "string") params[k] = v;
  }
  // The key is checked above and its parameters come from the server, so the
  // per-key argument types of t() cannot apply.
  return (t as (k: string, p: Record<string, string | number>) => string)(
    key,
    params,
  );
}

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

/** The badge of an outcome: tone, icon and the word. */
export function outcomeBadge(outcome: HistoryJob["outcome"]): {
  tone: "good" | "bad" | "outline";
  icon: string;
  label: string;
} {
  switch (outcome) {
    case "completed":
      return {
        tone: "good",
        icon: "circle-check",
        label: t("history.model.outcome.completed"),
      };
    case "repaired":
      return {
        tone: "good",
        icon: "wrench",
        label: t("history.model.outcome.repaired"),
      };
    case "failed":
      return {
        tone: "bad",
        icon: "circle-x",
        label: t("history.model.outcome.failed"),
      };
    case "cancelled":
      return {
        tone: "outline",
        icon: "x",
        label: t("history.model.outcome.cancelled"),
      };
  }
}

/** What the Output column says when there is no published path. */
export function outputText(j: HistoryJob): string {
  if (j.output_path) return j.output_path;
  return j.outcome === "cancelled" ? t("history.model.outputKept") : "—";
}
