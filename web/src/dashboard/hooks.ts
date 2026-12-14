import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type {
  Job,
  JobList,
  MetricsSeries,
  QueueJob,
  Status,
  StorageForecast,
  StorageInfo,
} from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import { fetchQueueList, fetchStatus } from "../queue/actions.ts";
import { POST_STATES } from "../queue/model.ts";

/** Time ranges of the dashboard; the telemetry ring keeps 24 h, so 7d is clamped to it. */
export const RANGES = [
  { value: "15m", seconds: 900 },
  { value: "1h", seconds: 3600 },
  { value: "6h", seconds: 6 * 3600 },
  { value: "24h", seconds: 24 * 3600 },
  { value: "7d", seconds: 7 * 24 * 3600 },
];
export const RING_SECONDS = 24 * 3600;

export const rangeSeconds = (v: string) =>
  Math.min(RING_SECONDS, RANGES.find((r) => r.value === v)?.seconds ?? 3600);

/** About 60 buckets, in whole multiples of the sampler's 10 s slots. */
export const stepFor = (windowSeconds: number) =>
  Math.max(10, Math.ceil(windowSeconds / 60 / 10) * 10);

const SERIES_POLL_MS = 15000;
const STORAGE_POLL_MS = 30000;
const POST_POLL_MS = 5000;

/** The throughput series of the chosen range, refreshed every few seconds. */
export function useSeries(range: string): {
  series: MetricsSeries | null;
  error: string;
} {
  const live = useLive();
  const [series, setSeries] = useState<MetricsSeries | null>(null);
  const [error, setError] = useState("");
  const win = rangeSeconds(range);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<MetricsSeries>(
        `/api/v1/metrics/series?window=${win}s&step=${stepFor(win)}s`,
      ).then(
        (s) => {
          if (!alive) return;
          setSeries(s);
          setError("");
        },
        (e: unknown) =>
          alive &&
          setError(
            e instanceof Error ? e.message : t("dashboard.hooks.chartError"),
          ),
      );
    void load();
    const timer = setInterval(() => void load(), SERIES_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [win, live.refetchTick]);
  return { series, error };
}

/** Volumes, their projected need and the free-space forecast. */
export function useStorage(): {
  info: StorageInfo | null;
  forecast: StorageForecast | null;
  reload: () => void;
} {
  const live = useLive();
  const [info, setInfo] = useState<StorageInfo | null>(null);
  const [forecast, setForecast] = useState<StorageForecast | null>(null);
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((t) => t + 1), []);
  useEffect(() => {
    let alive = true;
    const load = () => {
      api<StorageInfo>("/api/v1/storage").then(
        (i) =>
          alive && setInfo({ dirs: i.dirs ?? [], volumes: i.volumes ?? [] }),
        () => undefined,
      );
      api<StorageForecast>("/api/v1/storage/forecast?horizon=90m").then(
        (f) => alive && setForecast({ ...f, volumes: f.volumes ?? [] }),
        () => undefined,
      );
    };
    load();
    const timer = setInterval(load, STORAGE_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [live.refetchTick, live.stream.storageTick, tick]);
  return { info, forecast, reload };
}

export interface Today {
  count: number;
  bytes: number;
  /** Jobs completed yesterday. */
  yesterday: number;
}

const midnight = (daysAgo: number) => {
  const d = new Date();
  d.setHours(0, 0, 0, 0);
  d.setDate(d.getDate() - daysAgo);
  return d;
};

/** Jobs completed since local midnight, with yesterday's count to compare. */
export function useCompletedToday(): Today | null {
  const live = useLive();
  const [today, setToday] = useState<Today | null>(null);
  useEffect(() => {
    let alive = true;
    const load = async () => {
      try {
        const from = midnight(0).toISOString();
        const [t, y] = await Promise.all([
          api<JobList>(
            `/api/v1/history?state=completed&from=${encodeURIComponent(from)}&limit=200`,
          ),
          api<JobList>(
            `/api/v1/history?state=completed&from=${encodeURIComponent(midnight(1).toISOString())}&to=${encodeURIComponent(new Date(midnight(0).getTime() - 1000).toISOString())}&limit=1`,
          ),
        ]);
        if (alive)
          setToday({
            count: t.total,
            bytes: t.jobs.reduce((a, j) => a + j.bytes, 0),
            yesterday: y.total,
          });
      } catch {
        /* the card shows a dash */
      }
    };
    void load();
    const timer = setInterval(() => void load(), 30000);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [live.refetchTick, live.stream.summary?.total]);
  return today;
}

/** The latest finished jobs of any outcome. */
export function useRecent(limit: number): Job[] {
  const live = useLive();
  const [jobs, setJobs] = useState<Job[]>([]);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<JobList>(`/api/v1/history?limit=${limit}`).then(
        (h) => alive && setJobs(h.jobs ?? []),
        () => undefined,
      );
    void load();
    const timer = setInterval(() => void load(), 15000);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [limit, live.refetchTick, live.stream.summary?.total]);
  return jobs;
}

/** Jobs in verify, repair, extract or finalize. */
export function usePostJobs(): QueueJob[] {
  const live = useLive();
  const [jobs, setJobs] = useState<QueueJob[]>([]);
  const updates = live.stream.jobUpdates;
  useEffect(() => {
    let alive = true;
    const load = () =>
      fetchQueueList({ limit: 20, offset: 0, states: POST_STATES }).then(
        (l) => alive && setJobs(l.jobs ?? []),
        () => undefined,
      );
    void load();
    const timer = setInterval(() => void load(), POST_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [live.refetchTick, updates]);
  return jobs;
}

/** The global flags, kept current by the stream. */
export function useStatus(): Status | null {
  const live = useLive();
  const [status, setStatus] = useState<Status | null>(null);
  useEffect(() => {
    fetchStatus().then(setStatus, () => undefined);
  }, [live.refetchTick, live.stream.scheduleTick]);
  return live.stream.status ?? status;
}
