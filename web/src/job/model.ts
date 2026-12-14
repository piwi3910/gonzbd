import type {
  ArticleCell,
  JobFile,
  JobServer,
  JobState,
  Transition,
} from "../api/types.ts";
import { formatClock, speedChartUnit } from "../format.ts";
import { STATE_LABEL } from "../queue/model.ts";

/** The seven stages of the stepper, in order. */
export const STAGES = [
  "Queued",
  "Fetched",
  "Downloading",
  "Verify",
  "Repair",
  "Extract",
  "Finalize",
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
      const from = [...transitions].reverse().find((t) => t.to === "failed");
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
    c.done && `${c.done} done`,
    c.in_flight && `${c.in_flight} in flight`,
    c.missing_recoverable && `${c.missing_recoverable} missing, recoverable`,
    c.missing && `${c.missing} missing`,
    c.pending && `${c.pending} pending`,
  ]
    .filter(Boolean)
    .join(", ");

/** Article health: the share of articles that are not missing, null before any answer. */
export function health(t: ArticleCell | undefined): number | null {
  if (!t) return null;
  const known = t.done + t.missing + t.missing_recoverable;
  return known === 0 ? null : (t.done / known) * 100;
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
    return times.map((t) => (by.get(t) ?? 0) / scale);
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
export function timelineEntry(t: Transition): { title: string; sub: string } {
  const title = STATE_LABEL[t.to as JobState] ?? t.to;
  const sub =
    t.explanation ||
    (t.from ? `from ${STATE_LABEL[t.from as JobState] ?? t.from}` : "");
  return { title, sub };
}

export const clock = (iso: string): string => {
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hourCycle: "h23",
      });
};
