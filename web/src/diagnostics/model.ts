import type { MetricsSeries } from "../api/types.ts";
import {
  formatBytes,
  formatClock,
  formatFixed,
  formatNumber,
  formatSpeed,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import type { MetricsSummary, Verdict, VerdictFact } from "./types.ts";

/** A value shown to one decimal below 100 and whole above. */
export const pct = (n: number) =>
  `${formatFixed(n, n >= 100 ? 0 : n < 10 ? 1 : 0)}%`;

/** A whole number in the language in force. */
export const count = (n: number) => formatNumber(Math.round(n));

/** Milliseconds as "—" when unknown (zero or less), "4.2 ms" below ten, "31 ms" above. */
export const ms = (n: number) =>
  !Number.isFinite(n) || n <= 0
    ? "—"
    : n < 10
      ? `${formatFixed(n, 1)} ms`
      : `${formatNumber(Math.round(n))} ms`;

const two = (n: number) => String(n).padStart(2, "0");

/** Seconds as "0 s", "14 s", "2 m 10 s" or "1 h 05 m". */
export function secs(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "—";
  const s = Math.round(n);
  if (s < 60) return t("diagnostics.model.secs.s", { s });
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (h > 0) return t("diagnostics.model.secs.hm", { h, m: two(m) });
  return t("diagnostics.model.secs.ms", { m, s: two(s % 60) });
}

/** Uptime as "6 d 4 h", "4 h 12 m" or "9 m". */
export function uptime(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return "—";
  const s = Math.floor(n);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return t("diagnostics.model.uptime.dh", { d, h });
  if (h > 0) return t("diagnostics.model.uptime.hm", { h, m });
  return t("diagnostics.model.uptime.m", { m });
}

/** Share of b taken by a, as a 0..100 number clamped for a meter. */
export const share = (a: number, b: number) =>
  b > 0 ? Math.min(100, Math.max(0, (a / b) * 100)) : 0;

/** A verdict fact as text. */
export function factText(f: VerdictFact): string {
  switch (f.unit) {
    case "percent":
      return pct(f.value);
    case "bytes_per_sec":
      return formatSpeed(f.value);
    case "bytes":
      return formatBytes(f.value);
    case "ms":
      return ms(f.value);
    default:
      return count(f.value);
  }
}

/** CPU limit in cores: the container quota when there is one, else every core. */
export const cpuLimit = (s: MetricsSummary) =>
  s.process.cgroup_cpu_limit > 0
    ? s.process.cgroup_cpu_limit
    : s.process.cpu_cores;

/** "1.5" for 150 percent of one core. */
export const cores = (percent: number) =>
  percent >= 1000
    ? formatFixed(percent / 100, 0)
    : formatFixed(Math.round(percent / 10) / 10, 1);

/** Bytes as "1.04 / 2 GB" style pair sharing the larger unit. */
export function bytesPair(a: number, b: number): string {
  if (b <= 0) return formatBytes(a);
  const unit = b >= 1024 ** 3 ? 1024 ** 3 : 1024 ** 2;
  const name = unit === 1024 ** 3 ? "GiB" : "MiB";
  const f = (v: number) => formatFixed(v / unit, unit === 1024 ** 3 ? 2 : 0);
  return `${f(a)} / ${f(b)} ${name}`;
}

/** The labelled route classes of the API table. */
/** The entry of a table of keys for a name the server sent, if the table has it. */
const pick = <T extends Record<string, string>>(
  table: T,
  name: string,
): T[keyof T] | undefined =>
  Object.hasOwn(table, name)
    ? (table as unknown as Record<string, T[keyof T]>)[name]
    : undefined;

const API_KEYS = {
  native_api: "diagnostics.model.api.native",
  sabnzbd_api: "diagnostics.model.api.sabnzbd",
  ui: "diagnostics.model.api.ui",
  health: "diagnostics.model.api.health",
  metrics: "diagnostics.model.api.metrics",
} as const;

/** The name of a route class of the API table, or undefined for one the interface does not know. */
export const apiLabel = (cls: string): string | undefined => {
  const k = pick(API_KEYS, cls);
  return k ? t(k) : undefined;
};

const STAGE_KEYS = {
  download: "diagnostics.model.stage.download",
  verify: "diagnostics.model.stage.verify",
  repair: "diagnostics.model.stage.repair",
  extract: "diagnostics.model.stage.extract",
  finalize: "diagnostics.model.stage.finalize",
} as const;

/** The name of a pipeline stage; one the interface does not know is shown as the server named it. */
export const stageLabel = (s: string): string => {
  const k = pick(STAGE_KEYS, s);
  return k
    ? t(k)
    : s.charAt(0).toUpperCase() + s.slice(1).replace(/[_-]+/g, " ");
};

const last = (col?: (number | null)[]): number | null => {
  for (let i = (col?.length ?? 0) - 1; i >= 0; i--) {
    const v = col?.[i];
    if (typeof v === "number") return v;
  }
  return null;
};

/** Carries the last known value across gaps so the chart draws a line; leading gaps are zero. */
function fill(
  col: (number | null)[] | undefined,
  n: number,
  scale: (v: number) => number,
): number[] {
  const out: number[] = [];
  let prev = 0;
  for (let i = 0; i < n; i++) {
    const v = col?.[i];
    if (typeof v === "number") prev = scale(v);
    out.push(Math.round(prev * 10) / 10);
  }
  return out;
}

export interface ResourceLine {
  name: string;
  data: number[];
  latest: number | null;
}

/** The three lines of "Resources over time", in percent of their limit. Memory is left out without a container limit. */
export function resourceLines(
  series: MetricsSeries,
  cpuCores: number,
  memoryMax: number,
): ResourceLine[] {
  const n = series.points;
  const cpu = (v: number) => (cpuCores > 0 ? (v / (100 * cpuCores)) * 100 : 0);
  const lines: ResourceLine[] = [
    {
      name: t("diagnostics.model.line.cpu"),
      data: fill(series.cpu_percent, n, cpu),
      latest: null,
    },
    {
      name: t("diagnostics.model.line.workers"),
      data: fill(series.worker_cpu_percent, n, cpu),
      latest: null,
    },
  ];
  lines[0]!.latest = scaled(last(series.cpu_percent), cpu);
  lines[1]!.latest = scaled(last(series.worker_cpu_percent), cpu);
  if (memoryMax > 0) {
    const mem = (v: number) => (v / memoryMax) * 100;
    lines.push({
      name: t("diagnostics.model.line.memory"),
      data: fill(series.memory_bytes, n, mem),
      latest: scaled(last(series.memory_bytes), mem),
    });
  }
  return lines;
}

const scaled = (v: number | null, f: (v: number) => number) =>
  v == null ? null : f(v);

const CAUSE_KEYS = {
  provider: "diagnostics.model.cause.provider",
  decode: "diagnostics.model.cause.decode",
  disk: "diagnostics.model.cause.disk",
  memory: "diagnostics.model.cause.memory",
} as const;

/** A short name for the verdict: the limit, "none" when idle, or "no single limit". */
export function limitLabel(v: Pick<Verdict, "cause" | "idle">): string {
  if (v.idle) return t("diagnostics.model.cause.idle");
  const k = pick(CAUSE_KEYS, v.cause);
  return k ? t(k) : t("diagnostics.model.cause.none");
}

/** "just now", "5 minutes ago", "2 days ago". */
export function ago(iso: string, now = Date.now()): string {
  const at = new Date(iso).getTime();
  if (Number.isNaN(at)) return "—";
  const s = Math.max(0, Math.round((now - at) / 1000));
  if (s < 60) return t("diagnostics.model.ago.now");
  if (s < 3600)
    return t("diagnostics.model.ago.minutes", { n: Math.floor(s / 60) });
  if (s < 86400)
    return t("diagnostics.model.ago.hours", { n: Math.floor(s / 3600) });
  return t("diagnostics.model.ago.days", { n: Math.floor(s / 86400) });
}

/** Time labels for the chart axis: five evenly spaced points of the window. */
export function axisLabels(series: MetricsSeries): string[] {
  const start = new Date(series.start).getTime();
  if (Number.isNaN(start)) return [];
  return [0, 1, 2, 3, 4].map((i) =>
    formatClock(new Date(start + (series.window_seconds * 1000 * i) / 4)),
  );
}
