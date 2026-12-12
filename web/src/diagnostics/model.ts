import type { MetricsSeries } from "../api/types.ts";
import { formatBytes, formatClock, formatSpeed } from "../format.ts";
import type { MetricsSummary, Verdict, VerdictFact } from "./types.ts";

/** A value shown to one decimal below 100 and whole above. */
export const pct = (n: number) =>
  `${n >= 100 ? n.toFixed(0) : n.toFixed(n < 10 ? 1 : 0)}%`;

export const count = (n: number) => Math.round(n).toLocaleString("en-US");

/** Milliseconds as "—" when unknown (zero or less), "4.2 ms" below ten, "31 ms" above. */
export const ms = (n: number) =>
  !Number.isFinite(n) || n <= 0
    ? "—"
    : n < 10
      ? `${n.toFixed(1)} ms`
      : `${Math.round(n)} ms`;

/** Seconds as "0 s", "14 s", "2 m 10 s" or "1 h 05 m". */
export function secs(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "—";
  const s = Math.round(n);
  if (s < 60) return `${s} s`;
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (h > 0) return `${h} h ${String(m).padStart(2, "0")} m`;
  return `${m} m ${String(s % 60).padStart(2, "0")} s`;
}

/** Uptime as "6 d 4 h", "4 h 12 m" or "9 m". */
export function uptime(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return "—";
  const s = Math.floor(n);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d} d ${h} h`;
  if (h > 0) return `${h} h ${m} m`;
  return `${m} m`;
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
    ? (percent / 100).toFixed(0)
    : (Math.round(percent / 10) / 10).toFixed(1);

/** Bytes as "1.04 / 2 GB" style pair sharing the larger unit. */
export function bytesPair(a: number, b: number): string {
  if (b <= 0) return formatBytes(a);
  const unit = b >= 1024 ** 3 ? 1024 ** 3 : 1024 ** 2;
  const name = unit === 1024 ** 3 ? "GiB" : "MiB";
  const f = (v: number) => (v / unit).toFixed(unit === 1024 ** 3 ? 2 : 0);
  return `${f(a)} / ${f(b)} ${name}`;
}

/** The labelled route classes of the API table. */
export const API_LABEL: Record<string, string> = {
  native_api: "Native API",
  sabnzbd_api: "SABnzbd API",
  ui: "Web UI",
  health: "Health checks",
  metrics: "Metrics scrape",
};

const stage = (s: string) =>
  s.charAt(0).toUpperCase() + s.slice(1).replace(/[_-]+/g, " ");
export const stageLabel = stage;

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
      name: "gonzbd CPU",
      data: fill(series.cpu_percent, n, cpu),
      latest: null,
    },
    {
      name: "Workers CPU",
      data: fill(series.worker_cpu_percent, n, cpu),
      latest: null,
    },
  ];
  lines[0]!.latest = scaled(last(series.cpu_percent), cpu);
  lines[1]!.latest = scaled(last(series.worker_cpu_percent), cpu);
  if (memoryMax > 0) {
    const mem = (v: number) => (v / memoryMax) * 100;
    lines.push({
      name: "Memory",
      data: fill(series.memory_bytes, n, mem),
      latest: scaled(last(series.memory_bytes), mem),
    });
  }
  return lines;
}

const scaled = (v: number | null, f: (v: number) => number) =>
  v == null ? null : f(v);

const CAUSE_LABEL: Record<string, string> = {
  provider: "Provider throughput",
  decode: "Decode CPU",
  disk: "Disk writes",
  memory: "Memory",
};

/** A short name for the verdict: the limit, "none" when idle, or "no single limit". */
export function limitLabel(v: Pick<Verdict, "cause" | "idle">): string {
  if (v.idle) return "None, idle";
  return CAUSE_LABEL[v.cause] ?? "No single limit";
}

/** "just now", "5 minutes ago", "2 days ago". */
export function ago(iso: string, now = Date.now()): string {
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "—";
  const s = Math.max(0, Math.round((now - t) / 1000));
  const unit = (n: number, name: string) =>
    `${n} ${name}${n === 1 ? "" : "s"} ago`;
  if (s < 60) return "just now";
  if (s < 3600) return unit(Math.floor(s / 60), "minute");
  if (s < 86400) return unit(Math.floor(s / 3600), "hour");
  return unit(Math.floor(s / 86400), "day");
}

/** Time labels for the chart axis: five evenly spaced points of the window. */
export function axisLabels(series: MetricsSeries): string[] {
  const start = new Date(series.start).getTime();
  if (Number.isNaN(start)) return [];
  return [0, 1, 2, 3, 4].map((i) =>
    formatClock(new Date(start + (series.window_seconds * 1000 * i) / 4)),
  );
}
