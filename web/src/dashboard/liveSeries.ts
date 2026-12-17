import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { MetricsSeries } from "../api/types.ts";
import type { MetricsSummary } from "../diagnostics/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import { decodedRate, networkRate } from "../metrics/rates.ts";

// Series column names of the server's chart data (keyof MetricsSeries), not digest reads.
const NETWORK_COL =
  "network_bytes_per_sec" as const satisfies keyof MetricsSeries;
const DECODED_COL =
  "decoded_bytes_per_sec" as const satisfies keyof MetricsSeries;
type NetworkCol = typeof NETWORK_COL;
type DecodedCol = typeof DECODED_COL;

/** How often a chart of this window refetches: a short window moves fast, a month does not. */
export const pollMsFor = (windowSeconds: number) =>
  windowSeconds <= 3600 ? 10000 : windowSeconds <= 6 * 3600 ? 30000 : 60000;

/** Windows up to this long also move with the live digest between fetches. */
export const LIVE_MAX_SECONDS = 6 * 3600;

// The chart's series columns; the two rate columns are filled from the shared rate selectors.
type Col =
  | NetworkCol
  | DecodedCol
  | "connections"
  | "cpu_percent"
  | "worker_cpu_percent"
  | "memory_bytes"
  | "write_backlog_bytes";

const COLS: [Col, (m: MetricsSummary) => number][] = [
  [NETWORK_COL, networkRate],
  [DECODED_COL, decodedRate],
  [
    "connections",
    (m) => (m.servers ?? []).reduce((a, s) => a + s.active_connections, 0),
  ],
  ["cpu_percent", (m) => m.process?.cpu_percent ?? 0],
  ["worker_cpu_percent", (m) => m.process?.worker_cpu_percent ?? 0],
  ["memory_bytes", (m) => m.process?.resident_bytes ?? 0],
  ["write_backlog_bytes", (m) => m.local?.write_backlog_bytes ?? 0],
];

/** Live samples folded into the newest bucket since the last fetch. */
export interface LiveAcc {
  bucket: number;
  n: number;
  sums: Partial<Record<Col, number>>;
}

export const newAcc = (): LiveAcc => ({ bucket: -1, n: 0, sums: {} });

/**
 * The series with one digest folded in. The newest bucket becomes the mean of
 * the digests seen in it since the fetch (a bucket past the end is appended
 * and the oldest dropped), so the line moves every 2 s. The next fetch
 * replaces all of it: nothing here is kept, so no point appears twice.
 */
export function extendSeries(
  s: MetricsSeries,
  m: MetricsSummary,
  acc: LiveAcc,
): MetricsSeries {
  if (s.points < 1 || s.step_seconds < 1) return s;
  const at = Date.parse(m.time);
  const start = Date.parse(s.start);
  if (!Number.isFinite(at) || !Number.isFinite(start) || at < start) return s;
  const stepMs = s.step_seconds * 1000;
  const bucket = Math.floor((at - start) / stepMs);
  if (bucket < s.points - 1) return s; // the fetch already covers it
  if (bucket > s.points) return s; // the series is stale: the next fetch fixes it
  const abs = Math.floor(at / stepMs); // stable when the window shifts
  if (abs !== acc.bucket) {
    acc.bucket = abs;
    acc.n = 0;
    acc.sums = {};
  }
  acc.n++;
  const shift = Math.max(0, bucket - (s.points - 1));
  const out: MetricsSeries = {
    ...s,
    start: new Date(start + shift * stepMs).toISOString(),
  };
  for (const [col, pick] of COLS) {
    const old = s[col];
    if (!old) continue;
    acc.sums[col] = (acc.sums[col] ?? 0) + pick(m);
    const next = old.slice(Math.min(shift, old.length));
    while (next.length < s.points) next.push(null);
    next[s.points - 1] = acc.sums[col]! / acc.n;
    out[col] = next;
  }
  return out;
}

/**
 * The global series of a window, kept current. It refetches at a pace that
 * fits the window, at once when the tab becomes visible or the window gets
 * focus (a hidden tab's timers are throttled, so the chart lagged until a
 * reload), and moves with the live digest in between.
 */
export function useSeriesFeed(windowSeconds: number): {
  series: MetricsSeries | null;
  error: string;
} {
  const live = useLive();
  const [fetched, setFetched] = useState<MetricsSeries | null>(null);
  const [series, setSeries] = useState<MetricsSeries | null>(null);
  const [error, setError] = useState("");
  const acc = useRef<LiveAcc>(newAcc());
  const digest = live.stream.metrics;
  const latest = useRef(digest);
  latest.current = digest;
  // The digest a fetch already covers is not folded in again.
  const applied = useRef(digest);
  const win = windowSeconds;
  const step = Math.max(10, Math.ceil(win / 60 / 10) * 10);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<MetricsSeries>(
        `/api/v1/metrics/series?window=${win}s&step=${step}s`,
      ).then(
        (s) => {
          if (!alive) return;
          acc.current = newAcc();
          applied.current = latest.current;
          setFetched(s);
          setSeries(s);
          setError("");
        },
        (e: unknown) =>
          alive &&
          setError(
            e instanceof Error ? e.message : t("dashboard.hooks.chartError"),
          ),
      );
    const wake = () => {
      if (document.visibilityState !== "hidden") void load();
    };
    void load();
    const timer = setInterval(() => void load(), pollMsFor(win));
    document.addEventListener("visibilitychange", wake);
    window.addEventListener("focus", wake);
    return () => {
      alive = false;
      clearInterval(timer);
      document.removeEventListener("visibilitychange", wake);
      window.removeEventListener("focus", wake);
    };
  }, [win, step, live.refetchTick]);
  useEffect(() => {
    if (!digest || !fetched || win > LIVE_MAX_SECONDS) return;
    if (digest === applied.current) return;
    applied.current = digest;
    setSeries((cur) => extendSeries(cur ?? fetched, digest, acc.current));
  }, [digest]); // eslint-disable-line react-hooks/exhaustive-deps
  return { series, error };
}
