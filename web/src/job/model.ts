import { t } from "../i18n/index.ts";
import type {
  ArticleCell,
  JobFile,
  JobServer,
  JobState,
  Transition,
} from "../api/types.ts";
import { formatClock, locale, speedChartUnit } from "../format.ts";
import { STATE_LABEL } from "../queue/model.ts";

/** The seven stages of the stepper, in order. */
export const stages = (): string[] => [
  t("job.model.stage.queued"),
  t("job.model.stage.fetched"),
  t("job.model.stage.downloading"),
  t("job.model.stage.verify"),
  t("job.model.stage.repair"),
  t("job.model.stage.extract"),
  t("job.model.stage.finalize"),
];

/** Index of the stepper's current stage for a state; 7 means every stage is done. */
export function stageIndex(
  state: JobState,
  transitions: Transition[] = [],
): number {
  switch (state) {
    case "submitted":
      return 0;
    case "fetching_nzb":
      return 1;
    case "verifying":
      return 3;
    case "repairing":
      return 4;
    case "extracting":
      return 5;
    case "finalizing":
      return 6;
    case "completed":
      return 7;
    case "failed": {
      // The stage the job was in when it failed.
      const from = [...transitions].reverse().find((x) => x.to === "failed");
      return from ? stageIndex(from.from as JobState) : 2;
    }
    default:
      return 2;
  }
}

/** The colour class of an article map cell: the worst thing in it wins. */
export type CellTone = "bad" | "warn" | "info" | "good" | "none";

export function cellTone(c: ArticleCell): CellTone {
  if (c.missing > 0) return "bad";
  if (c.missing_recoverable > 0) return "warn";
  if (c.in_flight > 0) return "info";
  if (c.done > 0 && c.done >= c.pending) return "good";
  return "none";
}

export const cellTitle = (c: ArticleCell): string =>
  [
    c.done && t("job.model.cell.done", { n: c.done }),
    c.in_flight && t("job.model.cell.inFlight", { n: c.in_flight }),
    c.missing_recoverable &&
      t("job.model.cell.missingRecoverable", { n: c.missing_recoverable }),
    c.missing && t("job.model.cell.missing", { n: c.missing }),
    c.pending && t("job.model.cell.pending", { n: c.pending }),
  ]
    .filter(Boolean)
    .join(", ");

/** Article health: the share of articles that are not missing, null before any answer. */
export function health(cell: ArticleCell | undefined): number | null {
  if (!cell) return null;
  const known = cell.done + cell.missing + cell.missing_recoverable;
  return known === 0 ? null : (cell.done / known) * 100;
}

/** Percent of a file that is settled: written, or missing everywhere. */
export function filePercent(f: JobFile): number {
  if (f.segments === 0) return f.status === "done" ? 100 : 0;
  return Math.min(
    100,
    Math.round(((f.segments_done + f.missing_articles) / f.segments) * 100),
  );
}

/** The meter tones the design gives the servers, in order. */
export const SERVER_TONES = ["mint", "sky", "sky-light", "warn", "bad"];
export const SERVER_COLORS = [
  "var(--az-brand-mint)",
  "var(--az-brand-sky)",
  "var(--az-sky-light)",
  "var(--az-warn)",
  "var(--az-bad)",
];

/**
 * Lines up the servers' speed series on one time axis, in MiB/s or Mbit/s. A server that
 * has no point at a time counts as 0 there. Returns the clock labels too.
 */
export function chartSeries(servers: JobServer[]): {
  data: number[][];
  labels: string[];
} {
  const { scale } = speedChartUnit();
  const times = [
    ...new Set(servers.flatMap((s) => s.series.map((p) => p.t))),
  ].sort((a, b) => a - b);
  if (times.length < 2) return { data: [], labels: [] };
  const data = servers.map((s) => {
    const by = new Map(s.series.map((p) => [p.t, p.bps]));
    return times.map((at) => (by.get(at) ?? 0) / scale);
  });
  const n = Math.min(5, times.length);
  const labels = Array.from({ length: n }, (_, i) =>
    formatClock(
      new Date(
        (times[Math.round((i * (times.length - 1)) / Math.max(n - 1, 1))] ??
          0) * 1000,
      ),
    ),
  );
  return { data, labels };
}

/** Total speed per sampled time, for the speed card's trend line. */
export function totalTrend(servers: JobServer[]): number[] {
  const { data } = chartSeries(servers);
  if (data.length === 0) return [];
  return data[0]!.map((_, i) => data.reduce((a, s) => a + (s[i] ?? 0), 0));
}

/** The sentence of a health check: from the verdict, with the server's own text when the verdict is not one we know. */
export function healthDetail(c: { verdict: string; detail: string }): string {
  switch (c.verdict) {
    case "healthy":
      return t("job.health.detail.healthy");
    case "repairable":
      return t("job.health.detail.repairable");
    case "likely_to_fail":
      return t("job.health.detail.likely_to_fail");
    case "unknown":
      return t("job.health.detail.unknown");
    default:
      return c.detail;
  }
}

/** The headline of a health check verdict; the verdict itself when it is not one we know. */
export function healthTitle(verdict: string): string {
  switch (verdict) {
    case "healthy":
      return t("job.health.verdict.healthy");
    case "repairable":
      return t("job.health.verdict.repairable");
    case "likely_to_fail":
      return t("job.health.verdict.likely_to_fail");
    case "unknown":
      return t("job.health.verdict.unknown");
    default:
      return verdict;
  }
}

/** The post-processing level behind the three switches (0 none ... 3 unpack and delete). */
export type PostSwitch = "repair" | "extract" | "delete";

export const ppOn = (level: number, sw: PostSwitch): boolean =>
  level >= { repair: 1, extract: 2, delete: 3 }[sw];

/** The level after a switch is turned on or off; each level includes the ones below it. */
export function ppAfter(sw: PostSwitch, on: boolean): number {
  const level = { repair: 1, extract: 2, delete: 3 }[sw];
  return on ? level : level - 1;
}

/** Title and detail line of a timeline entry. */
export function timelineEntry(tr: Transition): {
  title: string;
  sub: string;
} {
  const title = STATE_LABEL[tr.to as JobState] ?? tr.to;
  const sub =
    tr.explanation ||
    (tr.from
      ? t("job.model.timeline.from", {
          state: STATE_LABEL[tr.from as JobState] ?? tr.from,
        })
      : "");
  return { title, sub };
}

export const clock = (iso: string): string => {
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleTimeString(locale(), {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hourCycle: "h23",
      });
};
